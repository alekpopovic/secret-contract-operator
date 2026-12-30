// Package contract validates key rules without Kubernetes API calls.
package contract

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"net/url"
	"regexp"
	"sync"
	"time"

	"k8s.io/utils/ptr"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

const Missing = "MissingKey"

type Result struct {
	CertificateExpiry, TokenExpiry time.Time
	Violations                     []api.SecretContractViolation
	Expiring                       bool
	Next                           time.Duration
}

// Validate returns only rule metadata. Never propagate parser errors or input bytes.
func Validate(spec api.SecretContractSpec, data map[string][]byte, now time.Time) Result {
	nonEmpty := true
	if spec.Policy != nil {
		nonEmpty = ptr.Deref(spec.Policy.FailIfKeyEmpty, true)
	}
	var result Result
	for _, rule := range spec.RequiredKeys {
		value, found := data[rule.Name]
		add := func(field, reason string) {
			result.Violations = append(result.Violations, api.SecretContractViolation{Key: rule.Name, Rule: field, Reason: reason, Message: "Key failed " + field + " validation"})
		}
		if !found {
			if ptr.Deref(rule.Required, true) {
				add("required", Missing)
			}
			continue
		}
		if len(value) == 0 && ptr.Deref(rule.NonEmpty, nonEmpty) {
			add("nonEmpty", "EmptyValue")
		}
		if rule.MinLength != nil && len(value) < int(*rule.MinLength) {
			add("minLength", "TooShort")
		}
		if rule.MaxLength != nil && len(value) > int(*rule.MaxLength) {
			add("maxLength", "TooLong")
		}
		if rule.Pattern != "" {
			matched, err := cachedMatch(rule.Pattern, value)
			if err != nil {
				add("pattern", "InvalidPattern")
			} else if !matched {
				add("pattern", "PatternMismatch")
			}
		}
		if rule.Format == api.SecretKeyFormatTLS || rule.Format == api.SecretKeyFormatJWT {
			if reason := result.expiry(rule, value, now); reason != "" {
				add("format", reason)
			}
		} else if !validFormat(rule.Format, value) {
			add("format", "InvalidFormat")
			continue
		}
		if !extraChecks(rule, value, data, now) {
			add("checks", "AdditionalCheckFailed")
		}
	}
	return result
}

func validFormat(format api.SecretKeyFormat, b []byte) bool {
	switch format {
	case "", api.SecretKeyFormatNone:
		return true
	case api.SecretKeyFormatConnection, api.SecretKeyFormatSSH, api.SecretKeyFormatYAML, api.SecretKeyFormatDocker:
		return structured(format, b)
	case api.SecretKeyFormatJSON:
		return json.Valid(b)
	case api.SecretKeyFormatURI:
		u, err := url.Parse(string(b))
		return err == nil && u.IsAbs() && !bytes.ContainsAny(b, " \t\r\n") && (u.Host != "" || u.Opaque != "" || u.Path != "")
	case api.SecretKeyFormatPEM:
		b = bytes.TrimSpace(b)
		if len(b) == 0 {
			return false
		}
		for len(b) > 0 {
			block, rest := pem.Decode(b)
			if block == nil || len(block.Bytes) == 0 || !bytes.HasPrefix(b, []byte("-----BEGIN ")) || bytes.Count(b[:len(b)-len(rest)], []byte("-----BEGIN ")) != 1 {
				return false
			}
			b = bytes.TrimSpace(rest)
		}
		return true
	}
	return false
}

// The cache contains public rule expressions only. Bound the number retained
// even under frequent edits and do not hold the lock while compiling or matching.
var patterns = struct {
	sync.Mutex
	entries map[string]*regexp.Regexp
}{entries: make(map[string]*regexp.Regexp)}

func cachedMatch(pattern string, value []byte) (bool, error) {
	patterns.Lock()
	re := patterns.entries[pattern]
	patterns.Unlock()
	if re == nil {
		var err error
		re, err = regexp.Compile(pattern)
		if err != nil {
			return false, err
		}
		patterns.Lock()
		if len(patterns.entries) >= 256 {
			clear(patterns.entries)
		}
		patterns.entries[pattern] = re
		patterns.Unlock()
	}
	return re.Match(value), nil
}

// ValidateSecret also verifies the Kubernetes Secret type.
func ValidateSecret(spec api.SecretContractSpec, data map[string][]byte, kind string, now time.Time) Result {
	result := Validate(spec, data, now)
	if kind == "" {
		kind = "Opaque"
	}
	if spec.SecretType != "" && spec.SecretType != kind {
		result.Violations = append(result.Violations, api.SecretContractViolation{Rule: "secretType", Reason: "TypeMismatch", Message: "Unexpected Secret type"})
	}
	return result
}
