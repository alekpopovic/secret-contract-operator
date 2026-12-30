package controller

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/client"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"github.com/alekpopovic/secret-contract-operator/internal/mutation"
)

const (
	rotatedAt  = "secret-contract.io/rotated-at"
	restartKey = "secret-contract.io/secret-resource-version"
)

func checkRotation(c *api.SecretContract, s *core.Secret, now time.Time) (bool, time.Duration) {
	p := c.Spec.Rotation
	if p == nil || p.MaxAge == nil {
		return true, 0
	}
	key := p.RotatedAtAnnotation
	if key == "" {
		key = rotatedAt
	}
	stamp, err := time.Parse(time.RFC3339, s.Annotations[key])
	if err != nil || stamp.After(now) || p.MaxAge.Duration <= 0 {
		condition(c, api.SecretContractRotationPolicySatisfied, false, "Current", "InvalidRotationTime")
		return false, 0
	}
	left := stamp.Add(p.MaxAge.Duration).Sub(now)
	condition(c, api.SecretContractRotationPolicySatisfied, left > 0, "Current", "RotationOverdue")
	return left > 0, left
}

func restarts(s api.SecretContractSpec) bool { return s.Rotation != nil && s.Rotation.RestartOnChange }
func wantsPatch(s api.SecretContractSpec) bool {
	return restarts(s) || (s.Injection != nil && s.Injection.Enabled && s.Injection.Managed)
}

func (r *SecretContractReconciler) apply(ctx context.Context, s api.SecretContractSpec, status *api.WorkloadContractStatus, obj client.Object, pod *core.PodTemplateSpec, version string) string {
	if !r.AllowMutation {
		return "MutationDisabled"
	}
	if !permits(obj.GetAnnotations()[consent], s.SecretRef.Name) {
		return "ConsentRequired"
	}
	if version == "" {
		return "ValidationPending"
	}
	before := obj.DeepCopyObject().(client.Object)
	if p := s.Injection; p != nil && p.Enabled && p.Managed && !mutation.Inject(&pod.Spec, s) {
		return "InjectionConflict"
	}
	if reason := checkPod(&pod.Spec, s); reason != configured {
		return reason
	}
	uid := string(obj.GetUID())
	restarting := false
	if restarts(s) && status.WorkloadUID == uid && status.SecretVersion != "" && status.SecretVersion != version {
		key := s.Rotation.RestartAnnotation
		if key == "" || key == restartKey {
			key = restartFor(s.SecretRef.Name)
		}
		if len(validation.IsQualifiedName(key)) != 0 {
			return "InvalidAnnotation"
		}
		if pod.Annotations == nil {
			pod.Annotations = map[string]string{}
		}
		restarting = pod.Annotations[key] != version
		pod.Annotations[key] = version
	}
	if !equality.Semantic.DeepEqual(before, obj) {
		patch := client.StrategicMergeFrom(before, client.MergeFromWithOptimisticLock{})
		if err := r.Patch(ctx, obj, patch); err != nil {
			patchFailures.Inc()
			return patchReason(err)
		}
		if restarting {
			restartsTotal.Inc()
		}
	}
	if restarts(s) {
		status.SecretVersion = version
		status.WorkloadUID = uid
	}
	return configured
}

// Only the public object name contributes to the annotation key.
func restartFor(name string) string {
	return fmt.Sprintf("%s-%x", restartKey, sha256.Sum256([]byte(name)))[:len(restartKey)+17]
}
func patchReason(err error) string {
	switch {
	case apierrors.IsConflict(err):
		return "PatchConflict"
	case apierrors.IsForbidden(err), apierrors.IsUnauthorized(err):
		return "PatchForbidden"
	case apierrors.IsInvalid(err), apierrors.IsBadRequest(err):
		return "PatchInvalid"
	case apierrors.IsNotFound(err):
		return missingResource
	default:
		return "PatchRetry"
	}
}
