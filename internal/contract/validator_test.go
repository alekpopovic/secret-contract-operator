package contract

import (
	"crypto/rand"
	"encoding/pem"
	"testing"
	"time"

	"k8s.io/utils/ptr"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func TestValidate(t *testing.T) {
	b := make([]byte, 8)
	rand.Read(b)
	for _, tc := range []struct {
		rule  api.SecretKeyRule
		value []byte
		want  string
	}{
		{api.SecretKeyRule{}, nil, Missing},
		{api.SecretKeyRule{Required: ptr.To(false)}, nil, ""},
		{api.SecretKeyRule{}, []byte{}, "EmptyValue"},
		{api.SecretKeyRule{NonEmpty: ptr.To(false)}, []byte{}, ""},
		{api.SecretKeyRule{MinLength: ptr.To(int32(9))}, b, "TooShort"},
		{api.SecretKeyRule{MaxLength: ptr.To(int32(7))}, b, "TooLong"},
		{api.SecretKeyRule{Pattern: "^$"}, b, "PatternMismatch"},
		{api.SecretKeyRule{Pattern: "["}, b, "InvalidPattern"},
		{api.SecretKeyRule{Format: api.SecretKeyFormatJSON}, []byte{'{'}, "InvalidFormat"},
		{api.SecretKeyRule{Format: api.SecretKeyFormatJSON}, []byte{'{', '}'}, ""},
		{api.SecretKeyRule{Format: api.SecretKeyFormatURI}, []byte("/relative"), "InvalidFormat"},
		{api.SecretKeyRule{Format: api.SecretKeyFormatURI}, []byte("https://example.org"), ""},
		{api.SecretKeyRule{Format: api.SecretKeyFormatPEM}, pem.EncodeToMemory(&pem.Block{Type: "TEST", Bytes: b}), ""},
		{api.SecretKeyRule{Format: api.SecretKeyFormatPEM}, b, "InvalidFormat"},
		{api.SecretKeyRule{}, b, ""},
	} {
		tc.rule.Name = "INPUT"
		data := map[string][]byte{}
		if tc.value != nil {
			data[tc.rule.Name] = tc.value
		}
		failures := Validate(api.SecretContractSpec{RequiredKeys: []api.SecretKeyRule{tc.rule}}, data, time.Now()).Violations
		if tc.want == "" && len(failures) != 0 || tc.want != "" && (len(failures) != 1 || failures[0].Reason != tc.want) {
			t.Errorf("unexpected validation result for %q", tc.want)
		}
	}
}
