package contract

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/ssh"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func TestStructured(t *testing.T) {
	for _, tc := range []struct {
		format api.SecretKeyFormat
		input  string
		want   bool
	}{
		{api.SecretKeyFormatDocker, `{"auths":{"example.org":{}}}`, false},
		{api.SecretKeyFormatDocker, `{}`, false},
		{api.SecretKeyFormatDocker, `{"auths":{"":null}}`, false},
		{api.SecretKeyFormatYAML, "[]", true},
		{api.SecretKeyFormatYAML, "---\n---", false},
		{api.SecretKeyFormatConnection, "redis://localhost", true},
		{api.SecretKeyFormatConnection, "http://localhost", false},
		{api.SecretKeyFormatSSH, "", false},
	} {
		if validFormat(tc.format, []byte(tc.input)) != tc.want {
			t.Errorf("unexpected result for %s", tc.format)
		}
	}
	if !conforms(`{"type":"array"}`, []byte("[]")) || conforms(`{"$ref":"file:///unavailable"}`, []byte("{}")) {
		t.Fatal("schema handling")
	}
}

func TestPublicVerification(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal("generation failed")
	}
	key, err := ssh.NewPublicKey(pub)
	if err != nil || !validFormat(api.SecretKeyFormatSSH, ssh.MarshalAuthorizedKey(key)) {
		t.Fatal("ssh verification")
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal("public encoding failed")
	}
	settings := &api.JWTChecks{PublicKey: string(pem.EncodeToMemory(&pem.Block{Type: publicPEMType, Bytes: der})), Audience: "service"}
	now := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.RegisteredClaims{Audience: jwt.ClaimStrings{"service"}, ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}).SignedString(priv)
	if err != nil || !checkJWT(settings, []byte(token), now) {
		t.Fatal("signature check failed")
	}
	settings.Audience = "other"
	if checkJWT(settings, []byte(token), now) {
		t.Fatal("accepted wrong audience")
	}
}

const exampleDomain = "example.org"

func TestConstraints(t *testing.T) {
	now := time.Now()
	r := api.SecretKeyRule{Name: "uri", AllowedSchemes: []string{"https"}, AllowedHosts: []string{exampleDomain}}
	for _, raw := range []string{"http://example.org", "https://other.org", "/relative"} {
		if extraChecks(r, []byte(raw), nil, now) {
			t.Fatal("accepted disallowed URI")
		}
	}
	if !extraChecks(r, []byte("https://EXAMPLE.org"), nil, now) {
		t.Fatal("host comparison failed")
	}
	r.JSONSchema = "{"
	if extraChecks(r, nil, nil, now) || conforms("{}", nil) {
		t.Fatal("invalid schema or input accepted")
	}
	r = api.SecretKeyRule{Name: "doc", Format: api.SecretKeyFormatJSON, JSONSchema: `{"type":"object"}`}
	s := api.SecretContractSpec{RequiredKeys: []api.SecretKeyRule{r}, SecretType: "kubernetes.io/tls", Policy: &api.ValidationPolicy{}}
	res := ValidateSecret(s, map[string][]byte{"doc": []byte("[]")}, "", now)
	if len(res.Violations) != 2 {
		t.Fatal("missing type or schema error")
	}
	for _, rule := range []api.SecretKeyRule{
		{Format: api.SecretKeyFormatTLS, TLS: &api.TLSChecks{}},
		{Format: api.SecretKeyFormatJWT, JWT: &api.JWTChecks{Issuer: "untrusted"}},
	} {
		if extraChecks(rule, nil, nil, now) {
			t.Fatal("missing input accepted")
		}
	}
	for _, data := range [][]byte{nil, []byte("a.b.c"), []byte("e30.e30.e30"), []byte("eyJhbGciOiJSUzI1NiJ9.e30.e30")} {
		if _, ok := jwtExpiry(data); ok {
			t.Fatal("invalid token accepted")
		}
	}
	if checkJWT(&api.JWTChecks{PublicKey: "invalid"}, nil, now) {
		t.Fatal("invalid verification key accepted")
	}
	if checkJWT(&api.JWTChecks{PublicKey: string(pem.EncodeToMemory(&pem.Block{Type: publicPEMType, Bytes: []byte{0}}))}, nil, now) {
		t.Fatal("invalid public key accepted")
	}
	if validFormat(api.SecretKeyFormatPEM, nil) || validFormat("unsupported", nil) {
		t.Fatal("invalid format accepted")
	}
}

func TestPatternCacheBounds(t *testing.T) {
	for i := range 300 {
		if matched, err := cachedMatch("^"+strconv.Itoa(i)+"$", nil); err != nil || matched {
			t.Fatal("unexpected pattern result")
		}
	}
	patterns.Lock()
	defer patterns.Unlock()
	if len(patterns.entries) > 256 {
		t.Fatal("unbounded cache")
	}
}

func TestParsingBudgets(t *testing.T) {
	if parsed, ok := yamlDocument([]byte("[]")); !ok || parsed == nil {
		t.Fatal("valid YAML rejected")
	}
	if !ValidSchema("{}") || ValidSchema(strings.Repeat(" ", 8193)) || ValidSchema("[") {
		t.Fatal("schema limits")
	}
	for _, raw := range []string{"- &a 1\n- *a", strings.Repeat("[", 36) + strings.Repeat("]", 36), strings.Repeat(" ", maxStructuredBytes+1)} {
		if _, ok := yamlDocument([]byte(raw)); ok {
			t.Fatal("unbounded YAML")
		}
	}
	if conforms("{}", make([]byte, maxStructuredBytes+1)) || conforms("{}", []byte(strings.Repeat("[", 36)+strings.Repeat("]", 36))) {
		t.Fatal("JSON limits")
	}
	n := 1
	if bounded(map[string]any{"nested": true}, 0, &n) {
		t.Fatal("node budget")
	}
}

func TestSchemaCache(t *testing.T) {
	for i := range 70 {
		rule := `{"minimum":` + strconv.Itoa(i) + "}"
		first := compileSchema(rule)
		if first == nil || first != compileSchema(rule) {
			t.Fatal("schema compilation")
		}
	}
	schemas.Lock()
	defer schemas.Unlock()
	if len(schemas.entries) > 64 {
		t.Fatal("schema cache limit")
	}
}
