package controller

import (
	"sync"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"

	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/metrics"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func gauge(name, help string) *prometheus.GaugeVec {
	return prometheus.NewGaugeVec(prometheus.GaugeOpts{Namespace: "secretcontract", Name: name, Help: help}, []string{"contract_namespace", "contract"})
}

var (
	tracked            sync.Map
	activeLeader       = prometheus.NewGauge(prometheus.GaugeOpts{Name: "secretcontract_active_leader", Help: "One while this manager runs leader-only tasks."})
	evaluations        = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "secretcontract_evaluations_total", Help: "Evaluated readiness outcomes before writing status."}, []string{"result"})
	statusWrites       = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "secretcontract_status_writes_total", Help: "Actual status update requests by result."}, []string{"result"})
	managed            = prometheus.NewGauge(prometheus.GaugeOpts{Name: "secretcontract_managed_resources_total", Help: "Number of evaluated contracts under management."})
	lastSuccess        = gauge("last_success_timestamp", "Unix time of most recent Ready evaluation in this process.")
	lastEvaluation     = gauge("last_evaluation_timestamp", "Unix time of latest evaluation.")
	certificate        = gauge("certificate_expiry_seconds", "Seconds to earliest TLS expiration at evaluation.")
	tokenExpiry        = gauge("jwt_expiry_seconds", "Seconds to earliest token expiration at evaluation.")
	externalGauge      = gauge("external_secret_ready", "ExternalSecret readiness.")
	workloadGauge      = gauge("workload_configured", "Whether all referenced workloads are configured.")
	patchFailures      = prometheus.NewCounter(prometheus.CounterOpts{Name: "secretcontract_patch_failures_total", Help: "Failed patch attempts."})
	validationDuration = prometheus.NewHistogram(prometheus.HistogramOpts{Name: "secretcontract_validation_duration_seconds", Help: "Local validation duration."})
	readiness          = gauge("ready", "One when the last evaluation succeeded.")
	missing            = gauge("missing_keys", "Number of required keys missing from an existing Secret.")
	age                = gauge("rotation_age_seconds", "Rotation age at last evaluation, if known.")
	failures           = prometheus.NewCounter(prometheus.CounterOpts{Name: "secretcontract_validation_failures_total", Help: "Evaluations with Ready false."})
	restartsTotal      = prometheus.NewCounter(prometheus.CounterOpts{Name: "secretcontract_restarts_total", Help: "Successful rollout annotation patches."})
	duration           = prometheus.NewHistogram(prometheus.HistogramOpts{Name: "secretcontract_reconcile_duration_seconds", Help: "Reconciliation time including API calls."})
)

func init() {
	metrics.Registry.MustRegister(activeLeader, evaluations, statusWrites, managed, lastSuccess, lastEvaluation, certificate, tokenExpiry, externalGauge, workloadGauge, patchFailures, validationDuration, readiness, missing, age, failures, restartsTotal, duration)
}

func forget(key client.ObjectKey) {
	if _, loaded := tracked.LoadAndDelete(key); loaded {
		managed.Dec()
	}
	for _, metric := range []*prometheus.GaugeVec{readiness, missing, age, lastSuccess, lastEvaluation, certificate, tokenExpiry, externalGauge, workloadGauge} {
		metric.DeleteLabelValues(key.Namespace, key.Name)
	}
}

type observation struct {
	cert, token  time.Time
	rotationLeft time.Duration
}

func (sample observation) observe(c *api.SecretContract) {
	ok := meta.IsStatusConditionTrue(c.Status.Conditions, string(api.SecretContractReady))
	left := sample.rotationLeft
	if _, loaded := tracked.LoadOrStore(client.ObjectKeyFromObject(c), true); !loaded {
		managed.Inc()
	}
	lastEvaluation.WithLabelValues(c.Namespace, c.Name).SetToCurrentTime()
	if ok {
		lastSuccess.WithLabelValues(c.Namespace, c.Name).SetToCurrentTime()
	}
	reportState(c, api.SecretContractExternalSecretReady, externalGauge)
	reportState(c, api.SecretContractWorkloadsConfigured, workloadGauge)
	reportExpiry(c, sample.cert, certificate)
	reportExpiry(c, sample.token, tokenExpiry)
	value := 1.0
	if !ok {
		failures.Inc()
		value = 0
	}
	readiness.WithLabelValues(c.Namespace, c.Name).Set(value)
	missing.WithLabelValues(c.Namespace, c.Name).Set(float64(len(c.Status.MissingKeys)))
	if p := c.Spec.Rotation; p != nil && p.MaxAge != nil && left != 0 {
		age.WithLabelValues(c.Namespace, c.Name).Set((p.MaxAge.Duration - left).Seconds())
	} else {
		age.DeleteLabelValues(c.Namespace, c.Name)
	}
}

func reportState(c *api.SecretContract, kind api.SecretContractConditionType, g *prometheus.GaugeVec) {
	if meta.FindStatusCondition(c.Status.Conditions, string(kind)) == nil {
		g.DeleteLabelValues(c.Namespace, c.Name)
		return
	}
	v := 0.0
	if meta.IsStatusConditionTrue(c.Status.Conditions, string(kind)) {
		v = 1
	}
	g.WithLabelValues(c.Namespace, c.Name).Set(v)
}
func reportExpiry(c *api.SecretContract, t time.Time, g *prometheus.GaugeVec) {
	if t.IsZero() {
		g.DeleteLabelValues(c.Namespace, c.Name)
		return
	}
	g.WithLabelValues(c.Namespace, c.Name).Set(time.Until(t).Truncate(time.Second).Seconds())
}
