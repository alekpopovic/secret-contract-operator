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
	"math/rand/v2"
	"time"

	apps "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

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
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"github.com/alekpopovic/secret-contract-operator/internal/contract"
	"github.com/alekpopovic/secret-contract-operator/internal/rulewatch"
)

type SecretContractReconciler struct {
	client.Client
	WatchRules, ClusterRules bool
	Grants                   map[string]bool
	AllowMutation            bool
	DisablePatterns          bool
	RequireSignedJWT         bool
	Workers                  int
	Reader                   client.Reader
	Recorder                 events.EventRecorder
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
		return ctrl.Result{}, safeError(err)
	}
	if !c.DeletionTimestamp.IsZero() {
		forget(req.NamespacedName)
		return ctrl.Result{}, nil
	}
	old := c.Status.DeepCopy()
	c.Status = api.SecretContractStatus{SecretName: c.Spec.SecretRef.Name, ObservedGeneration: c.Generation, LastChangedTime: old.LastChangedTime, LastCheckedTime: old.LastCheckedTime}
	key, allowed := r.secretKey(c)
	if allowed && old.SecretName == key.Name && restarts(c.Spec) {
		// Keep the previous rollout baseline while reads or shared rules are unavailable.
		c.Status.WorkloadStatuses = old.WorkloadStatuses
	}
	var reason string
	if allowed {
		reason = r.resolve(ctx, c)
	}
	if reason != "" {
		condition(c, api.SecretContractReady, false, "Satisfied", reason)
		return r.finish(ctx, c, old, time.Minute, observation{})
	}
	if !allowed || !r.permittedRules(c) {
		condition(c, api.SecretContractReady, false, "Satisfied", "ReferenceDenied")
		retry := 10 * time.Minute
		if allowed && c.Spec.TemplateRef != nil {
			// Templates are polled. A corrected rule must unblock an unchanged contract.
			retry = time.Minute
		}
		return r.finish(ctx, c, old, retry, observation{})
	}
	secret := &core.Secret{}
	err := r.Reader.Get(ctx, key, secret)
	if err != nil && !apierrors.IsNotFound(err) {
		condition(c, api.SecretContractReady, false, "Satisfied", "ReadFailed")
		_, writeErr := r.finish(ctx, c, old, 0, observation{})
		return ctrl.Result{}, errors.Join(errors.New("secret read failed"), writeErr)
	}
	c.Status.WorkloadStatuses = nil
	return r.evaluate(ctx, c, old, secret, err == nil, key.Namespace != c.Namespace)
}

func (r *SecretContractReconciler) secretKey(c *api.SecretContract) (client.ObjectKey, bool) {
	ref := c.Spec.SecretRef
	key := client.ObjectKey{Namespace: c.Namespace, Name: ref.Name}
	if ref.Namespace == "" || ref.Namespace == c.Namespace {
		return key, true
	}
	key.Namespace = ref.Namespace
	return key, r.Grants[c.Namespace+"/"+key.String()] && c.Spec.ExternalSecretRef == nil && len(c.Spec.WorkloadRefs) == 0 && !wantsPatch(c.Spec)
}

func (r *SecretContractReconciler) evaluate(ctx context.Context, c *api.SecretContract, old *api.SecretContractStatus, secret *core.Secret, exists, remote bool) (ctrl.Result, error) {
	var metrics observation
	ready, deadline := checkKeys(c, secret, exists, &metrics)
	interval := 10 * time.Minute
	if remote || c.Spec.TemplateRef != nil || c.Spec.PolicyRef != nil || c.Spec.ExternalSecretRef != nil || len(c.Spec.WorkloadRefs) > 0 {
		interval = time.Minute
	}
	interval -= time.Duration(rand.Int64N(int64(interval / 10)))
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
	if ready && exists {
		version = secret.ResourceVersion
	}
	ready = r.workloads(ctx, c, old, version) && ready
	condition(c, api.SecretContractReady, ready, "Satisfied", "Unsatisfied")
	metrics.rotationLeft = next
	ctrl.LoggerFrom(ctx).V(1).Info("Evaluated contract", "ready", ready, "violations", len(c.Status.Violations))
	out, err := r.finish(ctx, c, old, interval, metrics)
	for _, w := range c.Status.WorkloadStatuses {
		if w.Reason == "PatchConflict" || w.Reason == "PatchRetry" {
			return ctrl.Result{}, errors.Join(err, errors.New("retry workload update"))
		}
	}
	return out, err
}

func checkKeys(c *api.SecretContract, secret *core.Secret, exists bool, metrics *observation) (bool, time.Duration) {
	condition(c, api.SecretContractSecretExists, exists, "Found", "SecretMissing")
	if !exists {
		condition(c, api.SecretContractKeysValid, false, "Valid", "SecretMissing")
		return c.Spec.Policy != nil && !ptr.Deref(c.Spec.Policy.FailIfSecretMissing, true), 0
	}
	start := time.Now()
	result := contract.ValidateSecret(c.Spec, secret.Data, string(secret.Type), time.Now())
	validationDuration.Observe(time.Since(start).Seconds())
	metrics.cert, metrics.token = result.CertificateExpiry, result.TokenExpiry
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

// Publish metrics only after the API has accepted the status, or it already matches.
// A conflict requires a fresh reconciliation, never a replay of stale status.
func (r *SecretContractReconciler) finish(ctx context.Context, c *api.SecretContract, old *api.SecretContractStatus, after time.Duration, sample observation) (ctrl.Result, error) {
	if meta.IsStatusConditionTrue(c.Status.Conditions, string(api.SecretContractReady)) {
		evaluations.WithLabelValues("satisfied").Inc()
	} else {
		evaluations.WithLabelValues("unsatisfied").Inc()
	}
	err := r.publish(ctx, c, old)
	switch {
	case apierrors.IsConflict(err):
		return ctrl.Result{RequeueAfter: time.Second + time.Duration(rand.Int64N(int64(time.Second)))}, nil
	case apierrors.IsNotFound(err):
		forget(client.ObjectKeyFromObject(c))
		return ctrl.Result{}, nil
	case err != nil:
		return ctrl.Result{}, safeError(err)
	}
	sample.observe(c)
	return ctrl.Result{RequeueAfter: after}, nil
}

func (r *SecretContractReconciler) publish(ctx context.Context, c *api.SecretContract, old *api.SecretContractStatus) error {
	for i := range c.Status.Conditions {
		next := &c.Status.Conditions[i]
		prev := meta.FindStatusCondition(old.Conditions, next.Type)
		if prev != nil && prev.Status == next.Status {
			next.LastTransitionTime = prev.LastTransitionTime
		}
	}
	now := metav1.Now()
	if equality.Semantic.DeepEqual(*old, c.Status) {
		if old.LastCheckedTime != nil && now.Sub(old.LastCheckedTime.Time) < 5*time.Minute {
			return nil
		}
	} else {
		c.Status.LastChangedTime = &now
	}
	c.Status.LastCheckedTime = &now
	if err := r.Status().Update(ctx, c); err != nil {
		result := "error"
		if apierrors.IsConflict(err) {
			result = "conflict"
		}
		statusWrites.WithLabelValues(result).Inc()
		return err
	}
	statusWrites.WithLabelValues("success").Inc()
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
	return r.lookup(ctx, secretIndex, client.ObjectKeyFromObject(obj).String())
}
func (r *SecretContractReconciler) lookup(ctx context.Context, index, value string) []ctrl.Request {
	var list api.SecretContractList
	if err := r.List(ctx, &list, client.MatchingFields{index: value}); err != nil {
		ctrl.LoggerFrom(ctx).Error(safeError(err), "Cannot map dependency metadata")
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
		key, allowed := r.secretKey(o.(*api.SecretContract))
		if !allowed {
			return nil
		}
		return []string{key.String()}
	}); err != nil {
		return err
	}
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), &api.SecretContract{}, dependencyIndex, dependencies); err != nil {
		return err
	}
	if err := mgr.Add(manager.RunnableFunc(func(ctx context.Context) error {
		select {
		case <-mgr.Elected():
			activeLeader.Set(1)
			defer activeLeader.Set(0)
			<-ctx.Done()
		case <-ctx.Done():
		}
		return nil
	})); err != nil {
		return err
	}
	b := ctrl.NewControllerManagedBy(mgr).
		For(&api.SecretContract{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		WatchesMetadata(&core.Secret{}, handler.EnqueueRequestsFromMapFunc(r.requests))
	for kind, obj := range map[string]client.Object{"Deployment": &apps.Deployment{}, "StatefulSet": &apps.StatefulSet{}, "DaemonSet": &apps.DaemonSet{}} {
		b.WatchesMetadata(obj, r.mapDependency(kind), builder.WithPredicates(predicate.Funcs{UpdateFunc: workloadChanged}))
	}
	if r.WatchRules {
		for kind, obj := range rulewatch.Resources(r.ClusterRules) {
			b.WatchesMetadata(obj, r.mapDependency(kind))
		}
	}
	groupKind := schema.GroupKind{Group: "external-secrets.io", Kind: "ExternalSecret"}
	if mapping, err := mgr.GetRESTMapper().RESTMapping(groupKind); err == nil {
		obj := &metav1.PartialObjectMetadata{}
		obj.SetGroupVersionKind(mapping.GroupVersionKind)
		b.WatchesMetadata(obj, r.mapDependency(groupKind.Kind))
	}
	return b.WithOptions(controller.Options{MaxConcurrentReconciles: r.Workers}).Named("secretcontract").Complete(r)
}

const dependencyIndex = "contract.dependencies"

func dependencies(o client.Object) []string {
	c := o.(*api.SecretContract)
	out := make([]string, 0, len(c.Spec.WorkloadRefs)+3)
	for _, ref := range c.Spec.WorkloadRefs {
		out = append(out, string(ref.Kind)+"/"+c.Namespace+"/"+ref.Name)
	}
	if ref := c.Spec.TemplateRef; ref != nil {
		if ref.Kind == clusterRuleKind {
			out = append(out, ref.Kind+"/"+client.ObjectKey{Name: ref.Name}.String())
		} else {
			out = append(out, "SecretContractTemplate/"+c.Namespace+"/"+ref.Name)
		}
	}
	if ref := c.Spec.PolicyRef; ref != nil {
		out = append(out, "SecretContractPolicy/"+c.Namespace+"/"+ref.Name)
	}
	if ref := c.Spec.ExternalSecretRef; ref != nil {
		out = append(out, "ExternalSecret/"+c.Namespace+"/"+ref.Name)
	}
	return out
}
func (r *SecretContractReconciler) mapDependency(kind string) handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []ctrl.Request {
		return r.lookup(ctx, dependencyIndex, kind+"/"+client.ObjectKeyFromObject(o).String())
	})
}

func workloadChanged(e event.UpdateEvent) bool {
	return e.ObjectOld.GetGeneration() != e.ObjectNew.GetGeneration() ||
		e.ObjectOld.GetAnnotations()[consent] != e.ObjectNew.GetAnnotations()[consent] ||
		!e.ObjectOld.GetDeletionTimestamp().Equal(e.ObjectNew.GetDeletionTimestamp())
}
