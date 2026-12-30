package controller

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func TestExternal(t *testing.T) {
	obj := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "external-secrets.io/v1", "kind": "ExternalSecret",
		"metadata": map[string]any{"namespace": testNS, "name": "db"},
		"status":   map[string]any{"conditions": []any{map[string]any{"type": externalReady, "status": "True", "message": "untrusted"}}},
	}}
	r := SecretContractReconciler{Reader: fake.NewClientBuilder().WithObjects(obj).Build()}
	c := &api.SecretContract{}
	c.Namespace = testNS
	c.Spec.SecretRef.Name = "db"
	ref := &api.ExternalSecretReference{Name: "db"}
	c.Spec.ExternalSecretRef = ref
	c.Spec.Policy = &api.SecretContractPolicy{RequireExternalSecretReady: true}
	if !r.external(t.Context(), c) || c.Status.ExternalSecretStatus.Message != "" {
		t.Fatal("expected safe ready state")
	}
	c.Spec.SecretRef.Name = "other"
	if r.external(t.Context(), c) {
		t.Fatal("different target was accepted")
	}
	ref.Name = "missing"
	if r.external(t.Context(), c) {
		t.Fatal("missing required dependency")
	}
	c.Spec.Policy = nil
	if !r.external(t.Context(), c) || c.Status.ExternalSecretStatus.Ready {
		t.Fatal("optional dependency blocked readiness")
	}
	ref.Kind = "Secret"
	r.external(t.Context(), c)
	if c.Status.ExternalSecretStatus.Reason != unsupported {
		t.Fatal("unexpected resource allowed")
	}
}
