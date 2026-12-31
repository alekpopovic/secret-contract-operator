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
		api.SecretKeyFormatTLS: pem.EncodeToMemory(&pem.Block{Type: certificatePEMType, Bytes: der}),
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

func TestChainAndPair(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal("generation failed")
	}
	now := time.Now()
	cert := &x509.Certificate{SerialNumber: big.NewInt(42), DNSNames: []string{exampleDomain}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, priv)
	if err != nil {
		t.Fatal("certificate generation failed")
	}
	key, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal("key encoding failed")
	}
	b := pem.EncodeToMemory(&pem.Block{Type: certificatePEMType, Bytes: der})
	data := map[string][]byte{"ca": b, "pk": pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})}
	p := &api.TLSChecks{Hostname: exampleDomain, CAKey: "ca", PrivateKey: "pk"}
	if !checkTLS(p, b, data, now) {
		t.Fatal("chain rejected")
	}
	if !checkTLS(&api.TLSChecks{Hostname: exampleDomain}, b, nil, now) {
		t.Fatal("hostname verification failed")
	}
	var result Result
	if result.expiry(api.SecretKeyRule{Format: api.SecretKeyFormatTLS}, b, cert.NotBefore.Truncate(time.Second).Add(-time.Minute)) != "NotYetValid" || result.Next != time.Minute {
		t.Fatal("start boundary missed")
	}
	p.Hostname = "wrong.example.org"
	if checkTLS(p, b, data, now) {
		t.Fatal("invalid host allowed")
	}
	p.Hostname = ""
	delete(data, "pk")
	if checkTLS(p, b, data, now) {
		t.Fatal("missing key allowed")
	}
	p.PrivateKey = ""
	delete(data, "ca")
	if checkTLS(p, b, data, now) {
		t.Fatal("missing CA allowed")
	}
}

func TestInvalidCertificateEncoding(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	rule := api.SecretKeyRule{Format: api.SecretKeyFormatTLS}
	var result Result
	for _, kind := range []string{certificatePEMType, publicPEMType} {
		input := pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: make([]byte, 4)})
		if result.expiry(rule, input, now) != invalidCertificate {
			t.Fatal("malformed certificate accepted")
		}
	}
}

const certificatePEMType = "CERTIFICATE"
const publicPEMType = "PUBLIC KEY"

func TestIntermediateLifetime(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal("key generation")
	}
	issue := func(start, end time.Time) []byte {
		cert := &x509.Certificate{SerialNumber: big.NewInt(5), NotBefore: start, NotAfter: end}
		der, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, priv)
		if err != nil {
			t.Fatal("certificate generation")
		}
		return pem.EncodeToMemory(&pem.Block{Type: certificatePEMType, Bytes: der})
	}
	leaf := issue(now.Add(-time.Hour), now.Add(time.Hour))
	bundle := append(leaf, issue(now, now.Add(time.Minute))...)
	rule := api.SecretKeyRule{Format: api.SecretKeyFormatTLS, TLS: &api.TLSChecks{CheckChainExpiry: true}}
	var res Result
	if res.expiry(rule, bundle, now) != "" || res.Next != time.Minute || res.expiry(rule, bundle, now.Add(time.Minute)) != "Expired" {
		t.Fatal("issuer lifetime")
	}
	for _, kind := range []string{certificatePEMType, publicPEMType} {
		malformed := append(leaf, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: []byte{1}})...)
		if res.expiry(rule, malformed, now) != invalidCertificate {
			t.Fatal("malformed issuer")
		}
	}
}
