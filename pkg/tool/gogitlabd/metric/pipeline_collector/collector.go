package pipeline_collector

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/board_entry"
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	entries func() []*board_entry.Entry
	status  *prometheus.Desc
}
