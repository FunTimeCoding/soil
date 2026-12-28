package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/option"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/server"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/service"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/web"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/worker/hypervisor_observer"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	o *option.Proxmox,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	p := pool.New(o.Inventory, instanceClientBuilder(o, l, r))

	for _, i := range o.Inventory.Instances {
		_, e := p.Client(i.Name)
		errors.Panic(e)
	}

	shells := pool.New(o.Inventory, o.Shell)
	v := service.New(p, shells, o.Inventory, l, r)
	n := selection.New()
	result := &Daemon{
		inventory:    o.Inventory,
		pool:         p,
		shells:       shells,
		selection:    n,
		service:      v,
		server:       server.New(v, o.Inventory, r, t),
		modelContext: model_context.New(v, o.Inventory, n, r, t, l),
		observer: hypervisor_observer.New(
			v.Refresh,
			constant.PollInterval,
			l,
			r,
		),
		web: web.New(o.Inventory, v),
	}
	y.MustRegister(result.observer)

	if o.Netbox == nil {
		return result
	}

	result.netbox = o.Netbox()
	result.netboxGuard = peer.New(
		gonetboxdConstant.Identity.Name(),
		result.netbox.Address(),
		result.netbox,
		l,
		r,
	)
	result.service.WithNetbox(result.netbox, result.netboxGuard)
	result.reconcile = operation_clock.New(
		constant.ReconciliationClock,
		result.service.ReconcileAll,
		l,
		r,
		constant.ReconcileInterval)

	return result
}
