package contract

import (
	"strconv"
	"testing"
	"time"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func BenchmarkContracts(b *testing.B) {
	for _, count := range []int{1000, 10000} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			rules := make([]api.SecretContractSpec, count)
			for i := range rules {
				rules[i].RequiredKeys = []api.SecretKeyRule{{Name: "BENCH", Pattern: "^[[:ascii:]]+$"}}
			}
			data := map[string][]byte{"BENCH": make([]byte, 32)}
			now := time.Now()
			b.ReportAllocs()
			for b.Loop() {
				for _, spec := range rules {
					if len(Validate(spec, data, now).Violations) > 0 {
						b.Fatal("validation failed")
					}
				}
			}
		})
	}
}
