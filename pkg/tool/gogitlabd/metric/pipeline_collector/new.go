package pipeline_collector

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/board_entry"
	"github.com/prometheus/client_golang/prometheus"
)

func New(entries func() []*board_entry.Entry) *Collector {
	return &Collector{
		entries: entries,
		status: prometheus.NewDesc(
			constant.PipelineStatusMetric,
			constant.PipelineStatusHelp,
			[]string{
				constant.SourceLabel,
				constant.ProjectLabel,
				constant.ReferenceLabel,
				constant.StatusLabel,
			},
			nil,
		),
	}
}
