package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(r *prometheus.Registry) *Metric {
	m := &Metric{
		reconciled: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "goclauded_reconciled_total",
				Help: "Documents reconcile pushed to goqueryd, swept from it as no longer a session's current path, or failed on, by collection and outcome",
			},
			[]string{constant.Collection, constant.Outcome},
		),
		delivered: prometheus.NewHistogram(
			prometheus.HistogramOpts{
				Name:    "goclauded_delivery_characters",
				Help:    "Characters of each rendered hook delivery context",
				Buckets: []float64{500, 1000, 1500, 2000, 2500, 3000, 4000},
			},
		),
		oversize: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: "goclauded_delivery_oversize_total",
				Help: "Hook delivery contexts rendered over the delivery character limit",
			},
		),
	}
	r.MustRegister(m.reconciled, m.delivered, m.oversize)

	return m
}
