package mutation

import (
	"testing"

	core "k8s.io/api/core/v1"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func TestAdditiveInjection(t *testing.T) {
	for _, mode := range []api.SecretInjectionMode{api.SecretInjectionModeEnvVars, api.SecretInjectionModeEnvFrom} {
		t.Run(string(mode), func(t *testing.T) {
			pod := core.PodSpec{Containers: []core.Container{{Name: "main"}, {Name: "sidecar"}}}
			s := api.SecretContractSpec{
				SecretRef:    api.LocalSecretReference{Name: "cfg"},
				RequiredKeys: []api.SecretKeyRule{{Name: "HOST"}, {Name: "PORT", Required: new(false)}},
				Injection:    &api.InjectionPolicy{Enabled: true, ContainerName: "main", Mode: mode},
			}
			if Inject(&pod, s) {
				t.Fatal("unmanaged changes accepted")
			}
			s.Injection.Managed = true
			for range 2 {
				if !Inject(&pod, s) {
					t.Fatal("managed injection rejected")
				}
			}
			main, other := pod.Containers[0], pod.Containers[1]
			if len(other.Env)+len(other.EnvFrom) != 0 {
				t.Fatal("modified unselected container")
			}
			if mode == api.SecretInjectionModeEnvFrom {
				if len(main.EnvFrom) != 1 || main.EnvFrom[0].SecretRef.Name != "cfg" {
					t.Fatal("invalid envFrom")
				}
			} else {
				if len(main.Env) != 1 || main.Env[0].ValueFrom.SecretKeyRef.Key != "HOST" {
					t.Fatal("invalid env")
				}
				main.Env[0].ValueFrom = nil
				if Inject(&pod, s) || main.Env[0].ValueFrom != nil {
					t.Fatal("conflicting env overwritten")
				}
			}
		})
	}
}

func TestUnsupportedInjection(t *testing.T) {
	p := core.PodSpec{Containers: []core.Container{{}}}
	s := api.SecretContractSpec{Injection: &api.InjectionPolicy{Enabled: true, Managed: true, Mode: api.SecretInjectionModeVolume}}
	if Inject(&p, s) {
		t.Fatal("unexpected volume mutation")
	}
}
