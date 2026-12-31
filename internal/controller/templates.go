package controller

import (
	"context"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups=secrets.platform.io,resources=secretcontracttemplates;secretcontractpolicies;clustersecretcontracttemplates,verbs=get

// Resolve into the local working copy only. Only status is persisted.
func (r *SecretContractReconciler) resolve(ctx context.Context, c *api.SecretContract) bool {
	if p := c.Spec.PolicyRef; p != nil {
		obj := &api.SecretContractPolicy{}
		if c.Spec.Policy != nil || r.Reader.Get(ctx, client.ObjectKey{Namespace: c.Namespace, Name: p.Name}, obj) != nil || !obj.DeletionTimestamp.IsZero() {
			return false
		}
		c.Spec.Policy = &obj.Spec
	}
	ref := c.Spec.TemplateRef
	if ref == nil {
		return true
	}
	if len(c.Spec.RequiredKeys) > 0 {
		return false
	}
	switch ref.Kind {
	case "", "SecretContractTemplate":
		obj := &api.SecretContractTemplate{}
		if r.Reader.Get(ctx, client.ObjectKey{Namespace: c.Namespace, Name: ref.Name}, obj) != nil || !obj.DeletionTimestamp.IsZero() {
			return false
		}
		c.Spec.RequiredKeys = obj.Spec.RequiredKeys
	case clusterRuleKind:
		obj := &api.ClusterSecretContractTemplate{}
		if r.Reader.Get(ctx, client.ObjectKey{Name: ref.Name}, obj) != nil || !obj.DeletionTimestamp.IsZero() {
			return false
		}
		c.Spec.RequiredKeys = obj.Spec.RequiredKeys
	default:
		return false
	}
	return len(c.Spec.RequiredKeys) > 0
}

const clusterRuleKind = "ClusterSecretContractTemplate"
