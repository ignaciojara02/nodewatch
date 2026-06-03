// Package metrics defines the Prometheus metrics exposed by nodewatch.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// ProbeLatency records the latency of each probe, bucketed so Prometheus
	// can compute quantiles (p50/p99) with histogram_quantile().
	ProbeLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "nodewatch_probe_latency_seconds",
		Help:    "Latency of probes per target, in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"target"})

	// ProbeUp is 1 when the last probe succeeded, 0 otherwise.
	ProbeUp = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "nodewatch_probe_up",
		Help: "Whether the target is up (1) or down (0).",
	}, []string{"target"})

	// ProbeFailures counts failed probes per target.
	ProbeFailures = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nodewatch_probe_failures_total",
		Help: "Total number of failed probes per target.",
	}, []string{"target"})
)
