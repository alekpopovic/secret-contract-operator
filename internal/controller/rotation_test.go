package controller

import (
	"testing"
	"time"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func TestRotationAge(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	c := &api.SecretContract{}
	c.Spec.Rotation = &api.RotationPolicy{MaxAge: &metav1.Duration{Duration: time.Hour}}
	s := &core.Secret{}
	if ok, _ := checkRotation(c, s, now); ok {
		t.Fatal("missing timestamp passed")
	}
	s.Annotations = map[string]string{rotatedAt: now.Format(time.RFC3339)}
	if ok, left := checkRotation(c, s, now); !ok || left != time.Hour {
		t.Fatal("deadline mismatch")
	}
	if ok, _ := checkRotation(c, s, now.Add(time.Hour)); ok {
		t.Fatal("expired timestamp passed")
	}
}

func TestOptIn(t *testing.T) {
	d := &apps.Deployment{Name: testApp, Namespace: testNS, UID: "uid"}
	d.Annotations = map[string]string{consent: "db"}
	d.Spec.Template.Spec.Containers = []core.Container{{Name: testApp}}
	cl := fake.NewClientBuilder().WithObjects(d).Build()
	r := SecretContractReconciler{Client: cl, Reader: cl}
	c := &api.SecretContract{}
	c.Namespace = d.Namespace
	c.Spec.SecretRef.Name = "db"
	c.Spec.Injection = &api.InjectionPolicy{Enabled: true, Managed: true, Mode: api.SecretInjectionModeEnvFrom}
	c.Spec.Rotation = &api.RotationPolicy{RestartOnChange: true}
	c.Spec.WorkloadRefs = []api.WorkloadReference{{Kind: api.WorkloadKindDeployment, Name: d.Name}}
	run := func(version string, ok bool) {
		t.Helper()
		old := c.Status
		c.Status = api.SecretContractStatus{SecretName: c.Spec.SecretRef.Name}
		if r.workloads(t.Context(), c, &old, version) != ok {
			t.Fatal("unexpected workload result")
		}
		if err := cl.Get(t.Context(), client.ObjectKeyFromObject(d), d); err != nil {
			t.Fatal("deployment unavailable")
		}
	}
	run("1", false)
	r.AllowMutation = true
	run("", false)
	if len(d.Spec.Template.Spec.Containers[0].EnvFrom) != 0 {
		t.Fatal("unexpected injection")
	}
	run("1", true)
	if len(d.Spec.Template.Spec.Containers[0].EnvFrom) != 1 || len(d.Spec.Template.Annotations) != 0 {
		t.Fatal("invalid baseline")
	}
	run("2", true)
	if d.Spec.Template.Annotations[restartFor(c.Spec.SecretRef.Name)] != "2" {
		t.Fatal("restart missing")
	}
	rv := d.ResourceVersion
	run("2", true)
	if d.ResourceVersion != rv {
		t.Fatal("repeated patch")
	}
}

func TestIndependentAnnotations(t *testing.T) {
	if restartFor("db") == restartFor("cache") {
		t.Fatal("rollout key collision")
	}
	for _, name := range []string{"db", "cache"} {
		if len(restartFor(name)) > 85 {
			t.Fatal("annotation length")
		}
	}
}

func TestMutationBoundaries(t *testing.T) {
	d := &apps.Deployment{Name: "api"}
	d.Spec.Template.Spec.Containers = []core.Container{{Name: "target"}}
	r := SecretContractReconciler{AllowMutation: true}
	spec := api.SecretContractSpec{SecretRef: api.LocalSecretReference{Name: "db"}}
	run := func() string {
		return r.apply(t.Context(), spec, &api.WorkloadContractStatus{}, d, &d.Spec.Template, "1")
	}
	if run() != "ConsentRequired" {
		t.Fatal("missing consent")
	}
	d.Annotations = map[string]string{consent: spec.SecretRef.Name}
	if run() != "ReferenceMissing" {
		t.Fatal("missing reference")
	}
	spec.Injection = &api.InjectionPolicy{Enabled: true, Managed: true, Mode: api.SecretInjectionModeEnvVars}
	spec.RequiredKeys = []api.SecretKeyRule{{Name: testKey}}
	d.Spec.Template.Spec.Containers[0].Env = []core.EnvVar{{Name: testKey}}
	if run() != "InjectionConflict" {
		t.Fatal("conflict ignored")
	}
}

func TestConsentEvents(t *testing.T) {
	old := &apps.Deployment{}
	next := old.DeepCopy()
	next.Annotations = map[string]string{"unrelated": "changed"}
	e := event.UpdateEvent{ObjectOld: old, ObjectNew: next}
	if workloadChanged(e) {
		t.Fatal("unrelated metadata change")
	}
	next.Annotations[consent] = "db"
	if !workloadChanged(e) {
		t.Fatal("consent event ignored")
	}
	delete(next.Annotations, consent)
	next.Generation++
	if !workloadChanged(e) {
		t.Fatal("spec change ignored")
	}
}
