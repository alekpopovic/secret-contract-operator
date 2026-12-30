// Package contract validates key rules without Kubernetes API calls.
package contract

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"net/url"
	"regexp"

	"k8s.io/utils/ptr"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

const Missing = "MissingKey"

// Validate returns only rule metadata. Never propagate parser errors or input bytes.
func Validate(spec api.SecretContractSpec, data map[string][]byte) []api.SecretContractViolation {
	nonEmpty := true
	if spec.Policy != nil {
		nonEmpty = ptr.Deref(spec.Policy.FailIfKeyEmpty, true)
	}
	var failures []api.SecretContractViolation
	for _, rule := range spec.RequiredKeys {
		value, found := data[rule.Name]
		add := func(field, reason string) {
			failures = append(failures, api.SecretContractViolation{Key: rule.Name, Rule: field, Reason: reason, Message: "Key failed " + field + " validation"})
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
			matched, err := regexp.Match(rule.Pattern, value)
			if err != nil {
				add("pattern", "InvalidPattern")
			} else if !matched {
				add("pattern", "PatternMismatch")
			}
		}
		if !validFormat(rule.Format, value) {
			add("format", "InvalidFormat")
		}
	}
	return failures
}

func validFormat(format api.SecretKeyFormat, b []byte) bool {
	switch format {
	case "", api.SecretKeyFormatNone:
		return true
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
