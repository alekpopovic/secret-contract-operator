package controller

import (
	"context"
	"errors"
	"testing"
	"time"

	clientgoscheme "k8s.io/client-go/kubernetes/scheme"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

type outage struct{ client.Reader }

func (outage) Get(context.Context, client.ObjectKey, client.Object, ...client.GetOption) error {
	return errors.New("temporary read outage")
}

func TestRecovery(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := api.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	c := &api.SecretContract{Name: "retry", Namespace: testNS}
	c.Spec.SecretRef.Name = "db"
	c.Spec.Rotation = &api.RotationPolicy{RestartOnChange: true}
	c.Status.SecretName = "db"
	c.Status.WorkloadStatuses = []api.WorkloadContractStatus{{SecretVersion: "42"}}
	cl := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(c).WithObjects(c).Build()
	r := SecretContractReconciler{Client: cl, Reader: outage{}}
	key := client.ObjectKeyFromObject(c)
	if _, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key}); err == nil {
		t.Fatal("expected retry")
	}
	if err := cl.Get(t.Context(), key, c); err != nil || len(c.Status.WorkloadStatuses) != 1 || c.Status.WorkloadStatuses[0].SecretVersion != "42" {
		t.Fatal("lost restart baseline")
	}
}
func TestPatchReasons(t *testing.T) {
	res := schema.GroupResource{Group: "apps", Resource: "deployments"}
	for err, want := range map[error]string{
		apierrors.NewConflict(res, "x", errors.New("conflict")):   "PatchConflict",
		apierrors.NewForbidden(res, "x", errors.New("forbidden")): "PatchForbidden",
		apierrors.NewBadRequest("invalid"):                        "PatchInvalid",
		apierrors.NewNotFound(res, "x"):                           missingResource,
		context.DeadlineExceeded:                                  "PatchRetry",
	} {
		if patchReason(err) != want {
			t.Fatal("wrong retry classification")
		}
	}
}

func TestDependencyStates(t *testing.T) {
	const checkName = "checks"
	scheme := runtime.NewScheme()
	if err := api.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	template := &api.ClusterSecretContractTemplate{Name: "platform", Spec: api.TemplateSpec{RequiredKeys: []api.SecretKeyRule{{Name: testKey}}}}
	c := &api.SecretContract{Name: checkName, Namespace: testNS}
	c.Spec.SecretRef.Name = checkName
	c.Spec.TemplateRef = &api.TemplateReference{Name: "platform", Kind: clusterRuleKind}
	c.Spec.WorkloadRefs = []api.WorkloadReference{{Kind: api.WorkloadKindDaemonSet, Name: testApp}, {Kind: api.WorkloadKindStatefulSet, Name: testApp}}
	c.Spec.ExternalSecretRef = &api.ExternalSecretReference{Name: checkName}
	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(c, template).
		WithIndex(&api.SecretContract{}, dependencyIndex, dependencies).
		WithIndex(&api.SecretContract{}, secretIndex, func(client.Object) []string { return []string{testNS + "/checks"} }).Build()
	r := SecretContractReconciler{Client: cl, Reader: cl}
	if len(r.requests(t.Context(), c)) != 1 || len(r.lookup(t.Context(), dependencyIndex, "DaemonSet/"+testNS+"/"+testApp)) != 1 {
		t.Fatal("index mismatch")
	}
	if r.resolve(t.Context(), c) != "" || r.resolve(t.Context(), c) != "RuleConflict" {
		t.Fatal("template conflict handling")
	}
	if !r.workloads(t.Context(), c, &api.SecretContractStatus{}, "") || c.Status.WorkloadStatuses[0].Reason != missingResource {
		t.Fatal("optional workload missing")
	}
	c.Spec.Policy = &api.ValidationPolicy{RequireWorkloadReference: true}
	c.Spec.WorkloadRefs = nil
	if r.workloads(t.Context(), c, &api.SecretContractStatus{}, "") {
		t.Fatal("required workload missing")
	}
	condition(c, api.SecretContractExternalSecretReady, true, "Ready", "Pending")
	observation{}.observe(c)
	reportExpiry(c, time.Now(), certificate)
	forget(client.ObjectKeyFromObject(c))
	if _, err := r.Reconcile(t.Context(), ctrl.Request{Name: "absent", Namespace: testNS}); err != nil {
		t.Fatal("deletion handling")
	}
	if safeError(context.DeadlineExceeded) == context.DeadlineExceeded {
		t.Fatal("unfiltered client error")
	}
}

func TestReconcileFailures(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := api.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	for _, remote := range []bool{false, true} {
		c := &api.SecretContract{Name: "check", Namespace: testNS}
		c.Spec.SecretRef.Name = "db"
		if remote {
			c.Spec.SecretRef.Namespace = "restricted"
		} else {
			c.Spec.TemplateRef = &api.TemplateReference{Name: "missing"}
		}
		cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(c).WithStatusSubresource(c).Build()
		r := SecretContractReconciler{Client: cl, Reader: cl}
		key := client.ObjectKeyFromObject(c)
		if _, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key}); err != nil {
			t.Fatal(err)
		}
		if cl.Get(t.Context(), key, c) != nil || len(c.Status.Conditions) == 0 || c.Status.Conditions[0].Status != "False" {
			t.Fatal("expected failed dependency")
		}
	}
}

func TestCorrectedTemplateRecoversWithoutContractEdit(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := api.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	tmpl := &api.SecretContractTemplate{Name: "rules", Namespace: testNS}
	tmpl.Spec.RequiredKeys = []api.SecretKeyRule{{Name: testKey, Pattern: ".*"}}
	c := &api.SecretContract{Name: "recovery", Namespace: testNS}
	c.Spec.SecretRef.Name = c.Name
	c.Spec.TemplateRef = &api.TemplateReference{Name: tmpl.Name}
	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(c, tmpl).WithStatusSubresource(c).Build()
	r := SecretContractReconciler{Client: cl, Reader: cl, DisablePatterns: true}
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(c)}
	result, err := r.Reconcile(t.Context(), req)
	if err != nil || result.RequeueAfter != time.Minute {
		t.Fatal("blocked template was not scheduled for reevaluation")
	}
	if err := cl.Get(t.Context(), req.NamespacedName, c); err != nil || len(c.Status.Conditions) != 1 || c.Status.Conditions[0].Reason != "ReferenceDenied" {
		t.Fatal("blocked template must fail before the Secret read")
	}
	tmpl.Spec.RequiredKeys[0].Pattern = ""
	if err := cl.Update(t.Context(), tmpl); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Reconcile(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	if cl.Get(t.Context(), req.NamespacedName, c) != nil || len(c.Status.Conditions) == 0 || c.Status.Conditions[0].Reason != "SecretMissing" {
		t.Fatal("corrected template did not resume validation")
	}
}

func TestStatusConflictAndRecovery(t *testing.T) {
	scheme := runtime.NewScheme()
	if api.AddToScheme(scheme) != nil {
		t.Fatal("scheme")
	}
	c := &api.SecretContract{Name: "conflicted", Namespace: testNS}
	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(c).WithStatusSubresource(c).Build()
	key := client.ObjectKeyFromObject(c)
	defer forget(key)
	r := SecretContractReconciler{Client: cl, Reader: cl}
	if err := cl.Get(t.Context(), key, c); err != nil {
		t.Fatal(err)
	}
	stale := c.DeepCopy()
	c.Spec.SecretRef.Name = "fresh"
	if err := cl.Update(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	condition(stale, api.SecretContractReady, true, "Satisfied", "Pending")
	result, err := r.finish(t.Context(), stale, &api.SecretContractStatus{}, time.Minute, observation{})
	if err != nil || result.RequeueAfter < time.Second || result.RequeueAfter >= 2*time.Second {
		t.Fatal("expected conflict retry")
	}
	if _, ok := tracked.Load(key); ok {
		t.Fatal("unpublished status counted as ready")
	}
	condition(c, api.SecretContractReady, true, "Satisfied", "Pending")
	if _, err := r.finish(t.Context(), c, &api.SecretContractStatus{}, time.Minute, observation{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := tracked.Load(key); !ok {
		t.Fatal("missing successful observation")
	}
	if err := cl.Delete(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	if _, err := r.finish(t.Context(), c, &api.SecretContractStatus{}, 0, observation{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := tracked.Load(key); ok {
		t.Fatal("deleted contract retained")
	}
}

func TestSharedIndexes(t *testing.T) {
	c := &api.SecretContract{Namespace: testNS}
	c.Spec.TemplateRef = &api.TemplateReference{Name: "common"}
	c.Spec.PolicyRef = &api.PolicyReference{Name: "policy"}
	indexed := dependencies(c)
	if len(indexed) != 2 || indexed[0] != "SecretContractTemplate/default/common" || indexed[1] != "SecretContractPolicy/default/policy" {
		t.Fatal("missing namespaced indexes")
	}
	c.Spec.TemplateRef.Kind = clusterRuleKind
	if dependencies(c)[0] != "ClusterSecretContractTemplate/"+(client.ObjectKey{Name: "common"}).String() {
		t.Fatal("missing cluster index")
	}
}
