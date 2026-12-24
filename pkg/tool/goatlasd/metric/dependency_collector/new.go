package dependency_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	dependencies func(context.Context) ([]*dependency.Dependency, error),
) *Collector {
	return &Collector{
		dependencies: dependencies,
		resting: prometheus.NewDesc(
			constant.RestingMetric,
			constant.RestingHelp,
			[]string{
				constant.JobLabel,
				constant.PeerLabel,
				constant.MetricHostLabel,
			},
			nil,
		),
		scope: cancel_scope.New(),
	}
}
