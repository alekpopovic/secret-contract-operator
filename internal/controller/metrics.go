package controller

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/metrics"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

func gauge(name, help string) *prometheus.GaugeVec {
	return prometheus.NewGaugeVec(prometheus.GaugeOpts{Namespace: "secretcontract", Name: name, Help: help}, []string{"contract_namespace", "contract"})
}

var (
	readiness     = gauge("ready", "One when the last evaluation succeeded.")
	missing       = gauge("missing_keys", "Number of required keys missing from an existing Secret.")
	age           = gauge("rotation_age_seconds", "Rotation age at last evaluation, if known.")
	failures      = prometheus.NewCounter(prometheus.CounterOpts{Name: "secretcontract_validation_failures_total", Help: "Evaluations with Ready false."})
	restartsTotal = prometheus.NewCounter(prometheus.CounterOpts{Name: "secretcontract_restarts_total", Help: "Successful rollout annotation patches."})
	duration      = prometheus.NewHistogram(prometheus.HistogramOpts{Name: "secretcontract_reconcile_duration_seconds", Help: "Reconciliation time including API calls."})
)

func init() {
	metrics.Registry.MustRegister(readiness, missing, age, failures, restartsTotal, duration)
}

func forget(key client.ObjectKey) {
	for _, metric := range []*prometheus.GaugeVec{readiness, missing, age} {
		metric.DeleteLabelValues(key.Namespace, key.Name)
	}
}

func observe(c *api.SecretContract, ok bool, left time.Duration) {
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
