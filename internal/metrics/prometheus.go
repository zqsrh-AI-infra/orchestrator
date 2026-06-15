package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	RequestLatency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "request_latency_seconds",
			Help:    "Latency of inference requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"model_id", "instance_id"},
	)

	ActiveInferenceTasks = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_inference_tasks",
			Help: "Number of active inference tasks",
		},
	)

	InstanceErrorRate = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "instance_error_total",
			Help: "Total number of errors per instance",
		},
		[]string{"instance_id", "error_type"},
	)

	InstanceHealthy = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "instance_healthy",
			Help: "Whether an instance is healthy (1) or not (0)",
		},
		[]string{"instance_id", "model_id"},
	)

	RegistryInstances = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "registry_instances_total",
			Help: "Total number of registered instances",
		},
	)
)