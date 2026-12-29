package concern_collector

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	report func() *concern_report.Report,
	kinds ...string,
) *Collector {
	return &Collector{
		report: report,
		kinds:  kinds,
		held: prometheus.NewDesc(
			constant.Metric,
			constant.Help,
			[]string{constant.KindLabel},
			nil,
		),
		unchecked: prometheus.NewDesc(
			constant.UncheckedMetric,
			constant.UncheckedHelp,
			[]string{constant.KindLabel},
			nil,
		),
	}
}
