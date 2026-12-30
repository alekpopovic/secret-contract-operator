package contract

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func TestExpiry(t *testing.T) {
	now := time.Unix(1700000000, 0)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal("key generation failed")
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now, NotAfter: now.Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, priv)
	if err != nil {
		t.Fatal("certificate generation failed")
	}
	enc := base64.RawURLEncoding.EncodeToString
	token := enc([]byte(`{"alg":"EdDSA"}`)) + "." + enc([]byte(`{"exp":1700003600}`)) + "." + enc(pub)
	for format, b := range map[api.SecretKeyFormat][]byte{
		api.SecretKeyFormatTLS: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		api.SecretKeyFormatJWT: []byte(token),
	} {
		rule := api.SecretKeyRule{Name: "INPUT", Format: format, WarnBefore: &metav1.Duration{Duration: time.Minute}}
		run := func(at time.Time) Result {
			return Validate(api.SecretContractSpec{RequiredKeys: []api.SecretKeyRule{rule}}, map[string][]byte{rule.Name: b}, at)
		}
		if res := run(now); res.Expiring || res.Next != 59*time.Minute || len(res.Violations) > 0 {
			t.Fatal("invalid warning deadline")
		}
		if res := run(now.Add(59 * time.Minute)); !res.Expiring || res.Next != time.Minute {
			t.Fatal("missing warning")
		}
		if res := run(cert.NotAfter); len(res.Violations) != 1 || res.Violations[0].Reason != "Expired" {
			t.Fatal("expiration missed")
		}
	}
}
