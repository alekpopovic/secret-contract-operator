/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"errors"
	"time"

	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"github.com/alekpopovic/secret-contract-operator/internal/contract"
)

type SecretContractReconciler struct {
	client.Client
	AllowMutation bool
	Workers       int
	Reader        client.Reader
	Recorder      events.EventRecorder
}

// +kubebuilder:rbac:groups=secrets.platform.io,resources=secretcontracts,verbs=get;list;watch
// +kubebuilder:rbac:groups=secrets.platform.io,resources=secretcontracts/status,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

func (r *SecretContractReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	start := time.Now()
	defer func() { duration.Observe(time.Since(start).Seconds()) }()
	c := &api.SecretContract{}
	if err := r.Get(ctx, req.NamespacedName, c); err != nil {
		if apierrors.IsNotFound(err) {
			forget(req.NamespacedName)
		}
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if !c.DeletionTimestamp.IsZero() {
		forget(req.NamespacedName)
		return ctrl.Result{}, nil
	}
	old := c.Status.DeepCopy()
	c.Status = api.SecretContractStatus{SecretName: c.Spec.SecretRef.Name, ObservedGeneration: c.Generation, LastCheckedTime: old.LastCheckedTime}
	secret := &core.Secret{}
	err := r.Reader.Get(ctx, client.ObjectKey{Namespace: c.Namespace, Name: c.Spec.SecretRef.Name}, secret)
	if err != nil && !apierrors.IsNotFound(err) {
		return ctrl.Result{}, errors.New("secret read failed")
	}
	ready, deadline := checkKeys(c, secret, err == nil)
	interval := 10 * time.Minute
	if c.Spec.ExternalSecretRef != nil || len(c.Spec.WorkloadRefs) > 0 {
		interval = time.Minute
	}
	if deadline > 0 {
		interval = min(interval, deadline)
	}
	ready = r.external(ctx, c) && ready
	rotationOK, next := checkRotation(c, secret, time.Now())
	if next > 0 && next < interval {
		interval = next
	}
	ready = rotationOK && ready
	version := ""
	if ready && err == nil {
		version = secret.ResourceVersion
	}
	ready = r.workloads(ctx, c, old, version) && ready
	condition(c, api.SecretContractReady, ready, "Satisfied", "Unsatisfied")
	observe(c, ready, next)
	ctrl.LoggerFrom(ctx).V(1).Info("Evaluated contract", "ready", ready, "violations", len(c.Status.Violations))
	return ctrl.Result{RequeueAfter: interval}, r.publish(ctx, c, old)
}

func checkKeys(c *api.SecretContract, secret *core.Secret, exists bool) (bool, time.Duration) {
	condition(c, api.SecretContractSecretExists, exists, "Found", "SecretMissing")
	if !exists {
		condition(c, api.SecretContractKeysValid, false, "Valid", "SecretMissing")
		return c.Spec.Policy != nil && !ptr.Deref(c.Spec.Policy.FailIfSecretMissing, true), 0
	}
	result := contract.Validate(c.Spec, secret.Data, time.Now())
	c.Status.Violations = result.Violations
	if result.Expiring {
		condition(c, api.SecretContractExpiring, true, "ExpiryApproaching", "")
	}
	for _, v := range c.Status.Violations {
		if v.Reason == contract.Missing {
			c.Status.MissingKeys = append(c.Status.MissingKeys, v.Key)
		}
	}
	valid := len(c.Status.Violations) == 0
	condition(c, api.SecretContractKeysValid, valid, "Valid", "ValidationFailed")
	return valid, result.Next
}

func condition(c *api.SecretContract, kind api.SecretContractConditionType, ok bool, success, failure string) {
	state, reason := metav1.ConditionFalse, failure
	if ok {
		state, reason = metav1.ConditionTrue, success
	}
	meta.SetStatusCondition(&c.Status.Conditions, metav1.Condition{Type: string(kind), Status: state, Reason: reason, Message: reason, ObservedGeneration: c.Generation})
}

func (r *SecretContractReconciler) publish(ctx context.Context, c *api.SecretContract, old *api.SecretContractStatus) error {
	for i := range c.Status.Conditions {
		next := &c.Status.Conditions[i]
		prev := meta.FindStatusCondition(old.Conditions, next.Type)
		if prev != nil && prev.Status == next.Status {
			next.LastTransitionTime = prev.LastTransitionTime
		}
	}
	if equality.Semantic.DeepEqual(*old, c.Status) {
		return nil
	}
	now := metav1.Now()
	c.Status.LastCheckedTime = &now
	if err := r.Status().Update(ctx, c); err != nil {
		return client.IgnoreNotFound(err)
	}
	if r.Recorder != nil && meta.IsStatusConditionTrue(c.Status.Conditions, string(api.SecretContractExpiring)) && !meta.IsStatusConditionTrue(old.Conditions, string(api.SecretContractExpiring)) {
		r.Recorder.Eventf(c, nil, core.EventTypeWarning, "ExpiryApproaching", "Validate", "A certificate or token is approaching expiration")
	}
	ready := meta.FindStatusCondition(c.Status.Conditions, string(api.SecretContractReady))
	if r.Recorder != nil && ready != nil && !meta.IsStatusConditionPresentAndEqual(old.Conditions, ready.Type, ready.Status) {
		kind := core.EventTypeNormal
		if ready.Status != metav1.ConditionTrue {
			kind = core.EventTypeWarning
		}
		r.Recorder.Eventf(c, nil, kind, ready.Reason, "Validate", "Contract readiness is %s", ready.Status)
	}
	return nil
}

const secretIndex = "spec.secretRef.name"

func (r *SecretContractReconciler) requests(ctx context.Context, obj client.Object) []ctrl.Request {
	var list api.SecretContractList
	if err := r.List(ctx, &list, client.InNamespace(obj.GetNamespace()), client.MatchingFields{secretIndex: obj.GetName()}); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "Cannot map Secret metadata")
		return nil
	}
	out := make([]ctrl.Request, 0, len(list.Items))
	for i := range list.Items {
		out = append(out, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(&list.Items[i])})
	}
	return out
}

func (r *SecretContractReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), &api.SecretContract{}, secretIndex, func(o client.Object) []string {
		return []string{o.(*api.SecretContract).Spec.SecretRef.Name}
	}); err != nil {
		return err
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&api.SecretContract{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		WatchesMetadata(&core.Secret{}, handler.EnqueueRequestsFromMapFunc(r.requests)).
		WithOptions(controller.Options{MaxConcurrentReconciles: r.Workers}).Named("secretcontract").Complete(r)
}
