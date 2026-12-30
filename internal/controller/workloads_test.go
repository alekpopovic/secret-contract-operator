package controller

import (
	"testing"

	core "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func TestReferences(t *testing.T) {
	spec := api.SecretContractSpec{SecretRef: api.LocalSecretReference{Name: "db"}, RequiredKeys: []api.SecretKeyRule{{Name: "USER"}}}
	src := core.LocalObjectReference{Name: "db"}
	pod := core.PodSpec{Containers: []core.Container{{Name: "app"}, {Name: "sidecar"}}}
	ctr := &pod.Containers[0]
	check := func(reason string) {
		t.Helper()
		if got := checkPod(&pod, spec); got != reason {
			t.Fatalf("expected %s got %s", reason, got)
		}
	}
	ctr.EnvFrom = []core.EnvFromSource{{SecretRef: &core.SecretEnvSource{LocalObjectReference: src}}}
	check("ReferenceMissing")
	spec.Injection = &api.InjectionPolicy{Enabled: true, ContainerName: "app", Mode: api.SecretInjectionModeEnvFrom}
	check(configured)
	spec.Injection.Mode = api.SecretInjectionModeEnvVars
	key := &core.SecretKeySelector{LocalObjectReference: src, Key: "OTHER"}
	ctr.Env = []core.EnvVar{{ValueFrom: &core.EnvVarSource{SecretKeyRef: key}}}
	check("KeyReferenceMissing")
	key.Key = "USER"
	check(configured)
	key.Optional = ptr.To(true)
	check("OptionalReference")
	spec.Injection.Mode = api.SecretInjectionModeVolume
	pod.Volumes = []core.Volume{{Name: "vol", VolumeSource: core.VolumeSource{Secret: &core.SecretVolumeSource{SecretName: "db"}}}}
	check("ReferenceMissing")
	ctr.VolumeMounts = []core.VolumeMount{{Name: "vol"}}
	check(configured)
}
