package contract

import (
	"bytes"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"time"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

const invalidCertificate = "InvalidCertificate"

func (r *Result) schedule(after time.Duration) {
	if after > 0 && (r.Next == 0 || after < r.Next) {
		r.Next = after
	}
}

func (r *Result) expiry(rule api.SecretKeyRule, data []byte, now time.Time) string {
	var start, end time.Time
	if rule.Format == api.SecretKeyFormatTLS {
		if !validFormat(api.SecretKeyFormatPEM, data) {
			return invalidCertificate
		}
		block, rest := pem.Decode(bytes.TrimSpace(data))
		if block.Type != "CERTIFICATE" {
			return invalidCertificate
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return invalidCertificate
		}
		start, end = cert.NotBefore, cert.NotAfter
		if rule.TLS != nil && rule.TLS.CheckChainExpiry {
			for len(bytes.TrimSpace(rest)) > 0 {
				block, rest = pem.Decode(rest)
				if block == nil || block.Type != "CERTIFICATE" {
					return invalidCertificate
				}
				issuer, err := x509.ParseCertificate(block.Bytes)
				if err != nil {
					return invalidCertificate
				}
				if issuer.NotBefore.After(start) {
					start = issuer.NotBefore
				}
				if issuer.NotAfter.Before(end) {
					end = issuer.NotAfter
				}
			}
		}
	} else {
		seconds, ok := jwtExpiry(data)
		if !ok {
			return "InvalidToken"
		}
		end = time.Unix(seconds, 0)
	}
	earliest := &r.CertificateExpiry
	if rule.Format == api.SecretKeyFormatJWT {
		earliest = &r.TokenExpiry
	}
	if earliest.IsZero() || end.Before(*earliest) {
		*earliest = end
	}
	if now.Before(start) {
		r.schedule(start.Sub(now))
		return "NotYetValid"
	}
	left := end.Sub(now)
	if left <= 0 {
		return "Expired"
	}
	r.schedule(left)
	if w := rule.WarnBefore; w != nil {
		if left <= w.Duration {
			r.Expiring = true
		} else {
			r.schedule(left - w.Duration)
		}
	}
	if limit := rule.MinRemaining; limit != nil {
		if left <= limit.Duration {
			return "InsufficientLifetime"
		}
		r.schedule(left - limit.Duration)
	}
	return ""
}

// Only inspect compact serialization and the expiration claim. No authentication.
func jwtExpiry(data []byte) (int64, bool) {
	parts := bytes.SplitN(data, []byte("."), 4)
	if len(parts) != 3 {
		return 0, false
	}
	var header struct {
		Alg string `json:"alg"`
	}
	var claims struct {
		Exp *int64 `json:"exp"`
	}
	for i, part := range parts {
		raw, err := base64.RawURLEncoding.DecodeString(string(part))
		if err != nil || len(raw) == 0 {
			return 0, false
		}
		if i == 0 && (json.Unmarshal(raw, &header) != nil || header.Alg == "" || header.Alg == "none") {
			return 0, false
		}
		if i == 1 && json.Unmarshal(raw, &claims) != nil {
			return 0, false
		}
	}
	if claims.Exp == nil || *claims.Exp < 0 || *claims.Exp > 253402300799 {
		return 0, false
	}
	return *claims.Exp, true
}
