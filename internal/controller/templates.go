package controller

import (
	"context"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups=secrets.platform.io,resources=secretcontracttemplates;secretcontractpolicies;clustersecretcontracttemplates,verbs=get

const clusterRuleKind = "ClusterSecretContractTemplate"

func (r *SecretContractReconciler) readRule(ctx context.Context, key client.ObjectKey, obj client.Object, prefix string) string {
	err := r.Reader.Get(ctx, key, obj)
	switch {
	case apierrors.IsNotFound(err):
		return prefix + "Missing"
	case apierrors.IsForbidden(err), apierrors.IsUnauthorized(err):
		return prefix + "Forbidden"
	case err != nil:
		return prefix + "ReadFailed"
	case obj.GetDeletionTimestamp() != nil:
		return prefix + "Terminating"
	default:
		return ""
	}
}

// Resolve into the local working copy only. Only status is persisted.
func (r *SecretContractReconciler) resolve(ctx context.Context, c *api.SecretContract) string {
	spec := &c.Spec
	if (spec.PolicyRef != nil && spec.Policy != nil) || (spec.TemplateRef != nil && len(spec.RequiredKeys) > 0) {
		return "RuleConflict"
	}
	if p := spec.PolicyRef; p != nil {
		obj := &api.SecretContractPolicy{}
		if reason := r.readRule(ctx, client.ObjectKey{Namespace: c.Namespace, Name: p.Name}, obj, "Policy"); reason != "" {
			return reason
		}
		spec.Policy = &obj.Spec
	}
	ref := spec.TemplateRef
	if ref == nil {
		return ""
	}
	key := client.ObjectKey{Name: ref.Name}
	var reason string
	switch ref.Kind {
	case "", "SecretContractTemplate":
		key.Namespace = c.Namespace
		obj := &api.SecretContractTemplate{}
		reason = r.readRule(ctx, key, obj, "Template")
		spec.RequiredKeys = obj.Spec.RequiredKeys
	case clusterRuleKind:
		obj := &api.ClusterSecretContractTemplate{}
		reason = r.readRule(ctx, key, obj, "Template")
		spec.RequiredKeys = obj.Spec.RequiredKeys
	default:
		return "TemplateUnsupported"
	}
	if reason == "" && len(spec.RequiredKeys) == 0 {
		return "TemplateEmpty"
	}
	return reason
}
