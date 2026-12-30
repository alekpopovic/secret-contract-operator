// Package mutation implements explicitly enabled workload changes.
package mutation

import (
	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	core "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
)

// +kubebuilder:rbac:groups=apps,resources=deployments;statefulsets;daemonsets,verbs=patch

// Inject only adds references. Discard the entire working copy on conflict.
func Inject(pod *core.PodSpec, s api.SecretContractSpec) bool {
	p := s.Injection
	if p == nil || !p.Enabled || !p.Managed {
		return false
	}
	src := core.LocalObjectReference{Name: s.SecretRef.Name}
	for i := range pod.Containers {
		c := &pod.Containers[i]
		if p.ContainerName != "" && p.ContainerName != c.Name {
			continue
		}
		switch p.Mode {
		case api.SecretInjectionModeEnvFrom:
			found := false
			for _, env := range c.EnvFrom {
				if env.SecretRef != nil && env.SecretRef.Name == src.Name {
					found = true
				}
			}
			if !found {
				c.EnvFrom = append(c.EnvFrom, core.EnvFromSource{SecretRef: &core.SecretEnvSource{LocalObjectReference: src}})
			}
		case api.SecretInjectionModeEnvVars:
			for _, key := range s.RequiredKeys {
				if ptr.Deref(key.Required, true) && !addKey(c, src, key.Name) {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

func addKey(c *core.Container, src core.LocalObjectReference, key string) bool {
	for _, env := range c.Env {
		if env.Name != key {
			continue
		}
		return env.ValueFrom != nil && env.ValueFrom.SecretKeyRef != nil && env.ValueFrom.SecretKeyRef.Name == src.Name && env.ValueFrom.SecretKeyRef.Key == key
	}
	c.Env = append(c.Env, core.EnvVar{Name: key, ValueFrom: &core.EnvVarSource{SecretKeyRef: &core.SecretKeySelector{LocalObjectReference: src, Key: key}}})
	return true
}
