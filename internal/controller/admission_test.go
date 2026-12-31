package controller

import (
	"encoding/json"
	"testing"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func TestAdmission(t *testing.T) {
	r := SecretContractReconciler{}
	c := api.SecretContract{}
	req := admission.Request{}
	req.Kind.Group = api.GroupVersion.Group
	req.Kind.Kind = "SecretContract"
	check := func(want bool) {
		t.Helper()
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal("encode failed")
		}
		req.Object.Raw = raw
		if r.Admit(t.Context(), req).Allowed != want {
			t.Fatal("unexpected admission decision")
		}
	}
	check(true)
	c.Spec.RequiredKeys = []api.SecretKeyRule{{Pattern: "["}}
	check(false)
	c.Spec.RequiredKeys = nil
	c.Spec.Rotation = &api.RotationPolicy{RestartOnChange: true}
	check(false)
	r.AllowMutation = true
	check(true)
}

func TestGuards(t *testing.T) {
	if permits("database", "db") || permits("*", "db") || !permits("a, db", "db") {
		t.Fatal("invalid mutation grant")
	}
	c := &api.SecretContract{}
	c.Spec.RequiredKeys = []api.SecretKeyRule{{Pattern: "."}}
	r := SecretContractReconciler{DisablePatterns: true}
	if r.permittedRules(c) {
		t.Fatal("pattern override")
	}
	r.DisablePatterns = false
	c.Spec.SecretRef.Namespace = "remote"
	if r.permittedRules(c) {
		t.Fatal("remote pattern enabled")
	}
}

func TestInvalidAdmission(t *testing.T) {
	r := SecretContractReconciler{}
	req := admission.Request{}
	if r.Admit(t.Context(), req).Allowed {
		t.Fatal("invalid kind accepted")
	}
	req.Kind.Group = api.GroupVersion.Group
	req.Kind.Kind = "SecretContract"
	req.Object.Raw = []byte(`{"spec":{"rotation":{"restartAnnotation":"!"}}}`)
	if r.Admit(t.Context(), req).Allowed {
		t.Fatal("bad annotation accepted")
	}
	req.Object.Raw = []byte(`{"spec":{"secretRef":{"namespace":"remote"}}}`)
	if r.Admit(t.Context(), req).Allowed {
		t.Fatal("unauthorized read accepted")
	}
}

func TestSharedRuleAdmission(t *testing.T) {
	const localTemplate = "SecretContractTemplate"
	r := SecretContractReconciler{RequireSignedJWT: true}
	req := admission.Request{}
	req.Kind.Group = api.GroupVersion.Group
	for _, tc := range []struct {
		kind, body string
		allowed    bool
	}{
		{localTemplate, `{"spec":{"requiredKeys":[{"name":"K","pattern":"["}]}}`, false},
		{"ClusterSecretContractTemplate", `{"spec":{"requiredKeys":[{"name":"K","format":"JWT"}]}}`, false},
		{localTemplate, `{"spec":{"requiredKeys":[{"name":"K","jsonSchema":"{}"}]}}`, true},
		{localTemplate, `{"spec":{}}`, false},
		{"SecretContractPolicy", `{"spec":{"failIfKeyEmpty":true}}`, true},
		{"SecretContractPolicy", `{"spec":{"failIfKeyEmpty":[]}}`, false},
		{"Secret", "{}", false},
	} {
		req.Kind.Kind = tc.kind
		req.Object.Raw = []byte(tc.body)
		if r.Admit(t.Context(), req).Allowed != tc.allowed {
			t.Fatal("unexpected shared rule decision")
		}
	}
}
