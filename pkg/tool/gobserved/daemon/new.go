package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web"
)

func New(
	o *option.Observe,
	l *logger.Logger,
	r face.Reporter,
) *Daemon {
	errors.PanicOnError(instance.CheckReads(o.Inventory))
	p := pool.New(o.Inventory, prometheusBuilder(o, l, r))
	a := pool.New(o.Inventory, alertmanagerBuilder(o, l, r))
	dashboards := dashboard_set.New()
	m := metric.New(p, o.Inventory, dashboards, o.Clock)
	result := &Daemon{
		inventory:    o.Inventory,
		selection:    selection.New(),
		prometheus:   p,
		alertmanager: a,
		metric:       m,
		alert:        alert.New(a, p),
		dashboards:   dashboards,
		web:          web.New(m, o.Inventory, r),
	}

	for k := range o.Inventory.Instances {
		result.addInstance(o, &o.Inventory.Instances[k], l, r)
	}

	return result
}
