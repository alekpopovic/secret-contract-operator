package controller

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime"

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
	c.Spec.Policy = &api.ValidationPolicy{RequireExternalSecretReady: true}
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

func TestReferencesResolved(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := api.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	obj := &api.SecretContractTemplate{Name: "db", Namespace: testNS, Spec: api.TemplateSpec{RequiredKeys: []api.SecretKeyRule{{Name: testKey}}}}
	policy := &api.SecretContractPolicy{Name: "strict", Namespace: testNS}
	r := SecretContractReconciler{Reader: fake.NewClientBuilder().WithScheme(scheme).WithObjects(obj, policy).Build()}
	c := &api.SecretContract{Namespace: testNS}
	c.Spec.TemplateRef = &api.TemplateReference{Name: obj.Name}
	c.Spec.PolicyRef = &api.PolicyReference{Name: policy.Name}
	if r.resolve(t.Context(), c) != "" || c.Spec.Policy == nil || len(c.Spec.RequiredKeys) != 1 {
		t.Fatal("missing resolved rules")
	}
	c.Spec.Policy = nil
	c.Spec.RequiredKeys = nil
	c.Namespace = "other"
	if r.resolve(t.Context(), c) == "" {
		t.Fatal("namespace isolation failed")
	}
}
