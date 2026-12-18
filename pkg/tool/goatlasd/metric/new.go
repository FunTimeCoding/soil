package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(r *prometheus.Registry) *Metric {
	label := []string{constant.MetricSourceLabel}
	held := []string{constant.MetricHostLabel, constant.MetricStateLabel}
	m := &Metric{
		workloads: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "atlas_workloads",
				Help: "Workloads a source attributed in its last cycle",
			},
			label,
		),
		leases: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "atlas_leases",
				Help: "Leases a source reported in its last cycle",
			},
			label,
		),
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
		powerState: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "atlas_power_state",
				Help: "The power state a host last announced, 1 for the state it holds",
			},
			held,
		),
		announcements: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "atlas_power_state_announcements_total",
				Help: "Power state announcements a host made, by the state announced",
			},
			held,
		),
		resting: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: constant.RestingMetric,
				Help: constant.RestingHelp,
			},
			[]string{
				constant.JobLabel,
				constant.PeerLabel,
				constant.MetricHostLabel,
			},
		),
	}
	r.MustRegister(
		m.workloads,
		m.leases,
		m.sweptWorkloads,
		m.sweptLeases,
		m.failures,
		m.seconds,
		m.powerState,
		m.announcements,
		m.resting,
	)

	return m
}
