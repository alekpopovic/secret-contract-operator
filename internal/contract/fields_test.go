package contract

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"github.com/golang-jwt/jwt/v5"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestFields(t *testing.T) {
	rule := api.SecretKeyRule{RequiredFields: []string{"db.host"}, RequiresKeys: []string{"sidecar"}}
	values := map[string][]byte{"sidecar": nil}
	for _, format := range []api.SecretKeyFormat{api.SecretKeyFormatYAML, api.SecretKeyFormatJSON} {
		rule.Format = format
		if !dependenciesMet(rule, []byte(`{"db":{"host":false}}`), values) || dependenciesMet(rule, []byte(`{"db":{"host":null}}`), values) ||
			dependenciesMet(rule, nil, nil) || dependenciesMet(rule, nil, values) {
			t.Fatal("incorrect dependency handling")
		}
	}
	rule.Format = api.SecretKeyFormatJWT
	if dependenciesMet(rule, nil, values) {
		t.Fatal("fields on JWT")
	}
}

func TestRegistryStructure(t *testing.T) {
	raw := make([]byte, 48)
	rand.Read(raw)
	raw[0], raw[24] = 'a', ':'
	encoded := base64.StdEncoding.EncodeToString(raw)
	for _, tc := range []struct {
		entry registryEntry
		ok    bool
	}{
		{registryEntry{Auth: encoded}, true}, {registryEntry{IdentityToken: encoded}, true}, {registryEntry{Auth: "!"}, false},
	} {
		doc, err := json.Marshal(map[string]map[string]registryEntry{"auths": {exampleDomain: tc.entry}})
		if err != nil || validDocker(doc) != tc.ok {
			t.Fatal("registry check failed")
		}
	}
}

func TestClaimRequirements(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	key := make([]byte, 32)
	rand.Read(key)
	options := &api.JWTChecks{Subject: "client", RequireIssuedAt: true, RequireNotBefore: true, RequiredClaims: []string{roleClaim}}
	claims := jwt.MapClaims{"exp": now.Add(time.Hour).Unix(), issuedClaim: now.Unix(), nbfClaim: now.Unix(), "sub": options.Subject, roleClaim: true}
	check := func(want bool) {
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
		if err != nil || checkJWT(options, []byte(token), now) != want {
			t.Fatal("claims check failed")
		}
	}
	check(true)
	for _, k := range []string{issuedClaim, nbfClaim, "sub", roleClaim} {
		value := claims[k]
		delete(claims, k)
		check(false)
		claims[k] = value
	}
	for _, k := range []string{issuedClaim, nbfClaim} {
		claims[k] = now.Add(time.Minute).Unix()
		check(false)
		claims[k] = now.Unix()
	}
}

func TestRemainingLifetime(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	key := make([]byte, 32)
	rand.Read(key)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"exp": now.Add(time.Hour).Unix()}).SignedString(key)
	if err != nil {
		t.Fatal("generation failed")
	}
	rule := api.SecretKeyRule{Format: api.SecretKeyFormatJWT, MinRemaining: &metav1.Duration{Duration: time.Minute}}
	var result Result
	if result.expiry(rule, []byte(token), now) != "" || result.Next != 59*time.Minute || result.expiry(rule, []byte(token), now.Add(result.Next)) != "InsufficientLifetime" {
		t.Fatal("minimum lifetime boundary")
	}
}

const (
	roleClaim   = "role"
	issuedClaim = "iat"
	nbfClaim    = "nbf"
)
