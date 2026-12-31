package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(r *prometheus.Registry) *Metric {
	result := &Metric{
		failures: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: constant.FailureMetric,
				Help: constant.FailureHelp,
			},
		),
	}
	r.MustRegister(result.failures)

	return result
}
