package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
)

func New(
	o *option.Observe,
	l *logger.Logger,
	r face.Reporter,
) *Daemon {
	p := pool.New(o.Inventory, prometheusBuilder(o, l, r))
	a := pool.New(o.Inventory, alertmanagerBuilder(o, l, r))
	result := &Daemon{
		inventory:    o.Inventory,
		selection:    selection.New(),
		prometheus:   p,
		alertmanager: a,
		metric:       metric.New(p, o.Clock),
		alert:        alert.New(a, p),
		dashboards:   dashboard_set.New(),
	}

	for k := range o.Inventory.Instances {
		result.addInstance(o, &o.Inventory.Instances[k], l, r)
	}

	return result
}
