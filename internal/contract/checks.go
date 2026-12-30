package contract

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	schema "github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
	"golang.org/x/crypto/ssh"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func structured(format api.SecretKeyFormat, b []byte) bool {
	switch format {
	case api.SecretKeyFormatYAML:
		dec := yaml.NewDecoder(bytes.NewReader(b))
		var doc any
		if dec.Decode(&doc) != nil || doc == nil {
			return false
		}
		return dec.Decode(&doc) == io.EOF
	case api.SecretKeyFormatDocker:
		var config struct {
			Auths map[string]map[string]any `json:"auths"`
		}
		if json.Unmarshal(b, &config) != nil || len(config.Auths) == 0 {
			return false
		}
		for name, auth := range config.Auths {
			if name == "" || auth == nil {
				return false
			}
		}
		return true
	case api.SecretKeyFormatSSH:
		_, _, _, rest, err := ssh.ParseAuthorizedKey(b)
		if err == nil {
			return len(bytes.TrimSpace(rest)) == 0
		}
		_, err = ssh.ParsePrivateKey(b)
		return err == nil
	case api.SecretKeyFormatConnection:
		u, err := url.Parse(string(b))
		return err == nil && u.Hostname() != "" && slices.Contains([]string{"postgres", "postgresql", "mysql", "redis", "rediss"}, u.Scheme) && !bytes.ContainsAny(b, " \t\n\r")
	}
	return false
}

type offline struct{}

func (offline) Load(string) (any, error) { return nil, errors.New("external schema loading disabled") }

func conforms(rule string, data []byte) bool {
	doc, err := schema.UnmarshalJSON(strings.NewReader(rule))
	if err != nil {
		return false
	}
	input, err := schema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return false
	}
	compiler := schema.NewCompiler()
	compiler.UseLoader(offline{})
	const location = "https://schema.invalid/local"
	if compiler.AddResource(location, doc) != nil {
		return false
	}
	compiled, err := compiler.Compile(location)
	return err == nil && compiled.Validate(input) == nil
}

func extraChecks(rule api.SecretKeyRule, b []byte, data map[string][]byte, now time.Time) bool {
	if rule.JSONSchema != "" && !conforms(rule.JSONSchema, b) {
		return false
	}
	if len(rule.AllowedSchemes)+len(rule.AllowedHosts) > 0 {
		u, err := url.Parse(string(b))
		if err != nil || !u.IsAbs() || !allowed(rule.AllowedSchemes, u.Scheme) || !allowed(rule.AllowedHosts, u.Hostname()) {
			return false
		}
	}
	if rule.TLS != nil && (rule.Format != api.SecretKeyFormatTLS || !checkTLS(rule.TLS, b, data, now)) {
		return false
	}
	return rule.JWT == nil || (rule.Format == api.SecretKeyFormatJWT && checkJWT(rule.JWT, b, now))
}

func allowed(list []string, value string) bool {
	return len(list) == 0 || slices.ContainsFunc(list, func(item string) bool { return strings.EqualFold(item, value) })
}

func checkTLS(p *api.TLSChecks, b []byte, data map[string][]byte, now time.Time) bool {
	block, rest := pem.Decode(bytes.TrimSpace(b))
	if block == nil {
		return false
	}
	leaf, err := x509.ParseCertificate(block.Bytes)
	if err != nil || p.Hostname != "" && leaf.VerifyHostname(p.Hostname) != nil {
		return false
	}
	if p.PrivateKey != "" {
		if _, err := tls.X509KeyPair(b, data[p.PrivateKey]); err != nil {
			return false
		}
	}
	if !p.VerifyChain && p.CAKey == "" {
		return true
	}
	opts := x509.VerifyOptions{CurrentTime: now, DNSName: p.Hostname, Intermediates: x509.NewCertPool()}
	opts.Intermediates.AppendCertsFromPEM(rest)
	if p.CAKey != "" {
		opts.Roots = x509.NewCertPool()
		if !opts.Roots.AppendCertsFromPEM(data[p.CAKey]) {
			return false
		}
	}
	_, err = leaf.Verify(opts)
	return err == nil
}

func checkJWT(p *api.JWTChecks, b []byte, now time.Time) bool {
	options := []jwt.ParserOption{jwt.WithTimeFunc(func() time.Time { return now }), jwt.WithExpirationRequired(),
		jwt.WithValidMethods([]string{"RS256", "ES256", "EdDSA"})}
	if p.Issuer != "" {
		options = append(options, jwt.WithIssuer(p.Issuer))
	}
	if p.Audience != "" {
		options = append(options, jwt.WithAudience(p.Audience))
	}
	if p.PublicKey == "" {
		claims := &jwt.RegisteredClaims{}
		_, _, err := jwt.NewParser().ParseUnverified(string(b), claims)
		return err == nil && jwt.NewValidator(options...).Validate(claims) == nil
	}
	block, rest := pem.Decode([]byte(p.PublicKey))
	if block == nil || block.Type != "PUBLIC KEY" || len(bytes.TrimSpace(rest)) != 0 {
		return false
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return false
	}
	token, err := jwt.Parse(string(b), func(*jwt.Token) (any, error) { return key, nil }, options...)
	return err == nil && token.Valid
}
