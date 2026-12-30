package controller

import (
	"context"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

// +kubebuilder:rbac:groups=apps,resources=deployments;statefulsets;daemonsets,verbs=get;list;watch

const missingResource = "NotFound"
const configured = "Configured"

func (r *SecretContractReconciler) workloads(ctx context.Context, c *api.SecretContract, old *api.SecretContractStatus, version string) bool {
	required := (c.Spec.Policy != nil && c.Spec.Policy.RequireWorkloadReference) || wantsPatch(c.Spec)
	if len(c.Spec.WorkloadRefs) == 0 && !required {
		return true
	}
	all := len(c.Spec.WorkloadRefs) > 0
	for _, ref := range c.Spec.WorkloadRefs {
		if ref.APIRefVersion == "" {
			ref.APIRefVersion = "apps/v1"
		}
		status := api.WorkloadContractStatus{Name: ref.Name, Kind: ref.Kind, APIRefVersion: ref.APIRefVersion}
		if restarts(c.Spec) && old.SecretName == c.Spec.SecretRef.Name {
			for _, prev := range old.WorkloadStatuses {
				if prev.Name == ref.Name && prev.Kind == ref.Kind && prev.APIRefVersion == ref.APIRefVersion {
					status.SecretVersion = prev.SecretVersion
					status.WorkloadUID = prev.WorkloadUID
				}
			}
		}
		status.Reason = r.workload(ctx, c, &status, version)
		status.Configured = status.Reason == configured
		c.Status.WorkloadStatuses = append(c.Status.WorkloadStatuses, status)
		all = all && status.Configured
	}
	condition(c, api.SecretContractWorkloadsConfigured, all, configured, "WorkloadCheckFailed")
	return all || !required
}

func workloadObject(kind api.WorkloadKind) (client.Object, *core.PodTemplateSpec) {
	switch kind {
	case api.WorkloadKindDeployment:
		obj := &apps.Deployment{}
		return obj, &obj.Spec.Template
	case api.WorkloadKindDaemonSet:
		obj := &apps.DaemonSet{}
		return obj, &obj.Spec.Template
	case api.WorkloadKindStatefulSet:
		obj := &apps.StatefulSet{}
		return obj, &obj.Spec.Template
	}
	return nil, nil
}

func (r *SecretContractReconciler) workload(ctx context.Context, c *api.SecretContract, ref *api.WorkloadContractStatus, version string) string {
	obj, pod := workloadObject(ref.Kind)
	if obj == nil || ref.APIRefVersion != "apps/v1" {
		return unsupported
	}
	if err := r.Reader.Get(ctx, client.ObjectKey{Namespace: c.Namespace, Name: ref.Name}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return missingResource
		}
		return "ReadFailed"
	}
	if obj.GetDeletionTimestamp() != nil {
		return "Terminating"
	}
	if !wantsPatch(c.Spec) {
		return checkPod(&pod.Spec, c.Spec)
	}
	return r.apply(ctx, c.Spec, ref, obj, pod, version)
}

func checkPod(pod *core.PodSpec, spec api.SecretContractSpec) string {
	mode := api.SecretInjectionModeNone
	name := ""
	if i := spec.Injection; i != nil && i.Enabled {
		mode = i.Mode
		name = i.ContainerName
	}
	matched := false
	for i := range pod.Containers {
		ctr := &pod.Containers[i]
		if name != "" && name != ctr.Name {
			continue
		}
		matched = true
		reason := checkContainer(ctr, pod.Volumes, spec, mode)
		if reason != configured {
			return reason
		}
	}
	if !matched {
		return "ContainerMissing"
	}
	return configured
}

type references struct {
	keys          map[string]bool
	all, optional bool
}

func (refs *references) add(key string, optional *bool) {
	if ptr.Deref(optional, false) {
		refs.optional = true
		return
	}
	if key == "" {
		refs.all = true
		return
	}
	refs.keys[key] = true
}

func checkContainer(ctr *core.Container, volumes []core.Volume, spec api.SecretContractSpec, mode api.SecretInjectionMode) string {
	refs := references{keys: map[string]bool{}}
	anyMode := mode == "" || mode == api.SecretInjectionModeNone
	if anyMode || mode == api.SecretInjectionModeEnvFrom {
		for _, env := range ctr.EnvFrom {
			if src := env.SecretRef; src != nil && src.Name == spec.SecretRef.Name {
				refs.add("", src.Optional)
			}
		}
	}
	if anyMode || mode == api.SecretInjectionModeEnvVars {
		for _, env := range ctr.Env {
			if env.ValueFrom == nil {
				continue
			}
			if src := env.ValueFrom.SecretKeyRef; src != nil && src.Name == spec.SecretRef.Name {
				refs.add(src.Key, src.Optional)
			}
		}
	}
	if anyMode || mode == api.SecretInjectionModeVolume {
		refs.volumes(ctr, volumes, spec.SecretRef.Name)
	}
	if refs.all {
		return configured
	}
	if len(refs.keys) == 0 {
		if refs.optional {
			return "OptionalReference"
		}
		return "ReferenceMissing"
	}
	for _, rule := range spec.RequiredKeys {
		if ptr.Deref(rule.Required, true) && !refs.keys[rule.Name] {
			return "KeyReferenceMissing"
		}
	}
	return configured
}

func (refs *references) volumes(ctr *core.Container, volumes []core.Volume, name string) {
	mounted := map[string]bool{}
	for _, mount := range ctr.VolumeMounts {
		mounted[mount.Name] = true
	}
	for _, v := range volumes {
		if !mounted[v.Name] {
			continue
		}
		if v.Secret != nil && v.Secret.SecretName == name {
			refs.items(v.Secret.Items, v.Secret.Optional)
		}
		if v.Projected != nil {
			for _, source := range v.Projected.Sources {
				if s := source.Secret; s != nil && s.Name == name {
					refs.items(s.Items, s.Optional)
				}
			}
		}
	}
}

func (refs *references) items(items []core.KeyToPath, optional *bool) {
	if len(items) == 0 {
		refs.add("", optional)
	}
	for _, item := range items {
		refs.add(item.Key, optional)
	}
}
