package contract

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"github.com/golang-jwt/jwt/v5"
)

func claimsPresent(checks *api.JWTChecks, claims jwt.MapClaims) bool {
	for _, name := range checks.RequiredClaims {
		if claims[name] == nil {
			return false
		}
	}
	if checks.RequireIssuedAt {
		at, err := claims.GetIssuedAt()
		return at != nil && err == nil
	}
	return true
}

func dependenciesMet(rule api.SecretKeyRule, b []byte, data map[string][]byte) bool {
	for _, key := range rule.RequiresKeys {
		if _, ok := data[key]; !ok {
			return false
		}
	}
	if len(rule.RequiredFields) == 0 {
		return true
	}
	var input any
	switch rule.Format {
	case api.SecretKeyFormatJSON:
		nodes := 8192
		if len(b) > maxStructuredBytes || json.Unmarshal(b, &input) != nil || !bounded(input, 0, &nodes) {
			return false
		}
	case api.SecretKeyFormatYAML:
		input, _ = yamlDocument(b)
	default:
		return false
	}
	for _, path := range rule.RequiredFields {
		value := input
		for name := range strings.SplitSeq(path, ".") {
			object, _ := value.(map[string]any)
			value = object[name]
			if name == "" || value == nil {
				return false
			}
		}
	}
	return true
}

type registryEntry struct {
	Auth          string `json:"auth"`
	IdentityToken string `json:"identitytoken"`
	Username      string `json:"username"`
	Password      string `json:"password"`
}

func validDocker(b []byte) bool {
	var cfg struct {
		Auths map[string]registryEntry `json:"auths"`
	}
	if json.Unmarshal(b, &cfg) != nil || len(cfg.Auths) == 0 {
		return false
	}
	for name, entry := range cfg.Auths {
		if strings.TrimSpace(name) == "" {
			return false
		}
		if entry.Auth != "" {
			raw, err := base64.StdEncoding.DecodeString(entry.Auth)
			user, password, ok := bytes.Cut(raw, []byte(":"))
			if err != nil || !ok || len(user) == 0 || len(password) == 0 {
				return false
			}
		} else if strings.TrimSpace(entry.IdentityToken) == "" && (entry.Username == "" || entry.Password == "") {
			return false
		}
	}
	return true
}
