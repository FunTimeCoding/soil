package power_state_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	powerStates func(context.Context) ([]*power_state.PowerState, error)
	state       *prometheus.Desc
	scope       *cancel_scope.Scope
}
