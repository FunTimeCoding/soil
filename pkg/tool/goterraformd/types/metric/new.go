package metric

import (
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(r *prometheus.Registry) *Metric {
	m := &Metric{
		RunsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "terraform_run_total",
				Help: "Total number of terraform applies by outcome.",
			},
			[]string{provisionConstant.RunnerStatus},
		),
		ApplyDuration: prometheus.NewHistogram(
			prometheus.HistogramOpts{
				Name:    "terraform_apply_duration_seconds",
				Help:    "Duration of a single terraform apply.",
				Buckets: prometheus.DefBuckets,
			},
		),
		LockCleared: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: "terraform_lock_cleared_total",
				Help: "Orphaned terraform state locks force-unlocked before an apply.",
			},
		),
	}
	r.MustRegister(m.RunsTotal, m.ApplyDuration, m.LockCleared)

	return m
}
