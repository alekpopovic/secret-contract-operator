package contract

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"

	"encoding/pem"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	schema "github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/crypto/ssh"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func structured(format api.SecretKeyFormat, b []byte) bool {
	switch format {
	case api.SecretKeyFormatYAML:
		_, ok := yamlDocument(b)
		return ok
	case api.SecretKeyFormatDocker:
		return validDocker(b)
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
	if len(data) > maxStructuredBytes {
		return false
	}
	input, err := schema.UnmarshalJSON(bytes.NewReader(data))
	nodes := 8192
	if err != nil || !bounded(input, 0, &nodes) {
		return false
	}
	compiled := compileSchema(rule)
	return compiled != nil && compiled.Validate(input) == nil
}

func extraChecks(rule api.SecretKeyRule, b []byte, data map[string][]byte, now time.Time) bool {
	if !dependenciesMet(rule, b, data) {
		return false
	}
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
	if p.Subject != "" {
		options = append(options, jwt.WithSubject(p.Subject))
	}
	if p.RequireIssuedAt {
		options = append(options, jwt.WithIssuedAt())
	}
	if p.RequireNotBefore {
		options = append(options, jwt.WithNotBeforeRequired())
	}
	claims := jwt.MapClaims{}
	if p.PublicKey == "" {
		_, _, err := jwt.NewParser().ParseUnverified(string(b), claims)
		return err == nil && jwt.NewValidator(options...).Validate(claims) == nil && claimsPresent(p, claims)
	}
	block, rest := pem.Decode([]byte(p.PublicKey))
	if block == nil || block.Type != "PUBLIC KEY" || len(bytes.TrimSpace(rest)) != 0 {
		return false
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return false
	}
	token, err := jwt.ParseWithClaims(string(b), claims, func(*jwt.Token) (any, error) { return key, nil }, options...)
	return err == nil && token.Valid && claimsPresent(p, claims)
}
