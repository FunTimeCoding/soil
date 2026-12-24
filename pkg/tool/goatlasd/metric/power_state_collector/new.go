package power_state_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	powerStates func(context.Context) ([]*power_state.PowerState, error),
) *Collector {
	return &Collector{
		powerStates: powerStates,
		state: prometheus.NewDesc(
			constant.PowerStateMetric,
			constant.PowerStateHelp,
			[]string{constant.MetricHostLabel, constant.MetricStateLabel},
			nil,
		),
		scope: cancel_scope.New(),
	}
}
