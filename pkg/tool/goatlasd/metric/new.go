package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(r *prometheus.Registry) *Metric {
	label := []string{constant.MetricSourceLabel}
	held := []string{constant.MetricHostLabel, constant.MetricStateLabel}
	m := &Metric{
		sweptWorkloads: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "atlas_swept_workloads_total",
				Help: "Workloads swept after passing retention",
			},
			label,
		),
		sweptLeases: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "atlas_swept_leases_total",
				Help: "Leases swept after passing retention",
			},
			label,
		),
		failures: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "atlas_collect_failures_total",
				Help: "Cycles a source failed to collect or save",
			},
			label,
		),
		seconds: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "atlas_collect_seconds",
				Help:    "Seconds a source takes to collect and save",
				Buckets: prometheus.ExponentialBuckets(0.1, 2, 10),
			},
			label,
		),
		announcements: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "atlas_power_state_announcements_total",
				Help: "Power state announcements a host made, by the state announced",
			},
			held,
		),
	}
	r.MustRegister(
		m.sweptWorkloads,
		m.sweptLeases,
		m.failures,
		m.seconds,
		m.announcements,
	)

	return m
}
