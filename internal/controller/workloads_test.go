package controller

import (
	"testing"

	core "k8s.io/api/core/v1"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func TestReferences(t *testing.T) {
	spec := api.SecretContractSpec{SecretRef: api.LocalSecretReference{Name: "db"}, RequiredKeys: []api.SecretKeyRule{{Name: "USER"}}}
	src := core.LocalObjectReference{Name: "db"}
	pod := core.PodSpec{Containers: []core.Container{{Name: testApp}, {Name: "sidecar"}}}
	ctr := &pod.Containers[0]
	check := func(reason string) {
		t.Helper()
		if got := checkPod(&pod, spec); got != reason {
			t.Fatalf("expected %s got %s", reason, got)
		}
	}
	ctr.EnvFrom = []core.EnvFromSource{{SecretRef: &core.SecretEnvSource{LocalObjectReference: src}}}
	check("ReferenceMissing")
	spec.Injection = &api.InjectionPolicy{Enabled: true, ContainerName: testApp, Mode: api.SecretInjectionModeEnvFrom}
	check(configured)
	spec.Injection.Mode = api.SecretInjectionModeEnvVars
	key := &core.SecretKeySelector{LocalObjectReference: src, Key: "OTHER"}
	ctr.Env = []core.EnvVar{{ValueFrom: &core.EnvVarSource{SecretKeyRef: key}}}
	check("KeyReferenceMissing")
	key.Key = "USER"
	check(configured)
	key.Optional = new(true)
	check("OptionalReference")
	spec.Injection.Mode = api.SecretInjectionModeVolume
	pod.Volumes = []core.Volume{{Name: "vol", Secret: &core.SecretVolumeSource{SecretName: "db"}}}
	check("ReferenceMissing")
	ctr.VolumeMounts = []core.VolumeMount{{Name: "vol"}}
	check(configured)
}

func TestRemoteScope(t *testing.T) {
	c := &api.SecretContract{}
	c.Namespace = "tenant"
	c.Spec.SecretRef = api.LocalSecretReference{Name: "db", Namespace: "shared"}
	r := SecretContractReconciler{}
	if _, ok := r.secretKey(c); ok {
		t.Fatal("remote read without grant")
	}
	r.Grants = map[string]bool{"tenant/shared/db": true}
	if _, ok := r.secretKey(c); !ok {
		t.Fatal("explicit grant rejected")
	}
	c.Spec.WorkloadRefs = []api.WorkloadReference{{Name: testApp}}
	if _, ok := r.secretKey(c); ok {
		t.Fatal("remote workload allowed")
	}
}

func TestProjectedKeys(t *testing.T) {
	spec := api.SecretContractSpec{SecretRef: api.LocalSecretReference{Name: "db"}, RequiredKeys: []api.SecretKeyRule{{Name: testKey}}}
	pod := core.PodSpec{Containers: []core.Container{{Name: testApp, VolumeMounts: []core.VolumeMount{{Name: "cfg"}}}}}
	projection := &core.SecretProjection{Name: "db", Items: []core.KeyToPath{{Key: testKey, Path: "file"}}}
	pod.Volumes = []core.Volume{{Name: "cfg", Projected: &core.ProjectedVolumeSource{Sources: []core.VolumeProjection{{Secret: projection}}}}}
	if checkPod(&pod, spec) != configured {
		t.Fatal("mounted projection ignored")
	}
	projection.Items[0].Key = "unused-key"
	if checkPod(&pod, spec) != "KeyReferenceMissing" {
		t.Fatal("incorrect projection accepted")
	}
	spec.Injection = &api.InjectionPolicy{Enabled: true, ContainerName: "absent"}
	if checkPod(&pod, spec) != "ContainerMissing" {
		t.Fatal("missing container accepted")
	}
}
