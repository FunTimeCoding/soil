package document_collector

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(counts func() map[string]int) *Collector {
	return &Collector{
		counts: counts,
		count: prometheus.NewDesc(
			constant.DocumentCountMetric,
			constant.DocumentCountHelp,
			[]string{constant.Collection},
			nil,
		),
	}
}
