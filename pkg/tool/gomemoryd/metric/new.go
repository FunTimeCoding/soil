package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(r *prometheus.Registry) *Metric {
	result := &Metric{
		reconciled: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: constant.ReconciledMetric,
				Help: "Memories the reconcile pushed to goqueryd, swept from it as no longer indexed, or failed on, by collection and outcome",
			},
			[]string{constant.CollectionLabel, constant.OutcomeLabel},
		),
	}
	r.MustRegister(result.reconciled)

	return result
}
