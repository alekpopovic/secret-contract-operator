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
