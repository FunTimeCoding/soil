package dependency_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	dependencies func(context.Context) ([]*dependency.Dependency, error)
	resting      *prometheus.Desc
	scope        *cancel_scope.Scope
}
