package contract

import (
	"testing"
	"time"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func FuzzFormats(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 1, 2, 255})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 4096 {
			t.Skip()
		}
		for _, format := range []api.SecretKeyFormat{api.SecretKeyFormatTLS, api.SecretKeyFormatJWT, api.SecretKeyFormatJSON, api.SecretKeyFormatDocker, api.SecretKeyFormatYAML, api.SecretKeyFormatPEM, api.SecretKeyFormatURI, api.SecretKeyFormatConnection} {
			spec := api.SecretContractSpec{RequiredKeys: []api.SecretKeyRule{{Name: "K", Format: format}}}
			result := Validate(spec, map[string][]byte{"K": b}, time.Unix(1, 0))
			for _, v := range result.Violations {
				if v.Key != "K" || v.Message != "Key failed "+v.Rule+" validation" {
					t.Fatal("unexpected diagnostic")
				}
			}
		}
	})
}
