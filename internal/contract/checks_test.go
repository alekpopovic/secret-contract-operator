package contract

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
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
		{api.SecretKeyFormatDocker, `{"auths":{"example.org":{}}}`, true},
		{api.SecretKeyFormatDocker, `{}`, false},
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
	settings := &api.JWTChecks{PublicKey: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})), Audience: "service"}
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
