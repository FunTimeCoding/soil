package issue_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/issue_count"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	counts func(context.Context) ([]*issue_count.Count, error),
) *Collector {
	return &Collector{
		counts: counts,
		issues: prometheus.NewDesc(
			constant.IssueMetric,
			constant.IssueHelp,
			[]string{constant.ServiceLabel},
			nil,
		),
		scope: cancel_scope.New(),
	}
}
