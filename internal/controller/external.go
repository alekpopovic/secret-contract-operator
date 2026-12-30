package controller

import (
	"context"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

const externalReady = "Ready"
const unsupported = "UnsupportedReference"

// +kubebuilder:rbac:groups=external-secrets.io,resources=externalsecrets,verbs=get;list;watch

// Restrict dynamic reads to ESO. Never copy provider-supplied diagnostics.
func (r *SecretContractReconciler) external(ctx context.Context, c *api.SecretContract) bool {
	required := c.Spec.Policy != nil && c.Spec.Policy.RequireExternalSecretReady
	ref := c.Spec.ExternalSecretRef
	if ref == nil {
		if required {
			condition(c, api.SecretContractExternalSecretReady, false, externalReady, "ReferenceRequired")
		}
		return !required
	}
	reason := r.externalReason(ctx, client.ObjectKey{Namespace: c.Namespace, Name: ref.Name}, ref, c.Spec.SecretRef.Name)
	ready := reason == externalReady
	c.Status.ExternalSecretStatus = &api.ExternalSecretContractStatus{Name: ref.Name, Ready: ready, Reason: reason}
	condition(c, api.SecretContractExternalSecretReady, ready, reason, reason)
	return !required || ready
}

func (r *SecretContractReconciler) externalReason(ctx context.Context, key client.ObjectKey, ref *api.ExternalSecretReference, expected string) string {
	obj := &unstructured.Unstructured{}
	version := ref.APIRefVersion
	if version == "" {
		version = "external-secrets.io/v1"
	}
	if (ref.Kind != "" && ref.Kind != "ExternalSecret") || (version != "external-secrets.io/v1" && version != "external-secrets.io/v1beta1") {
		return unsupported
	}
	obj.SetAPIVersion(version)
	obj.SetKind("ExternalSecret")
	if err := r.Reader.Get(ctx, key, obj); err != nil {
		switch {
		case apierrors.IsNotFound(err):
			return missingResource
		case meta.IsNoMatchError(err):
			return "Unavailable"
		default:
			return "ReadFailed"
		}
	}
	target, _, err := unstructured.NestedString(obj.Object, "spec", "target", "name")
	if target == "" {
		target = obj.GetName()
	}
	if err != nil || target != expected {
		return "TargetMismatch"
	}
	conditions, _, _ := unstructured.NestedSlice(obj.Object, "status", "conditions")
	for _, raw := range conditions {
		item, _ := raw.(map[string]any)
		if item["type"] == externalReady && item["status"] == "True" && obj.GetDeletionTimestamp() == nil {
			return externalReady
		}
	}
	return "NotReady"
}
