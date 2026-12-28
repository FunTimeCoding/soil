package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/option"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/server"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/service"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
)

func New(
	o *option.Band,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	p := pool.New(o.Inventory, instanceClientBuilder(o, l, r))

	for _, i := range o.Inventory.Instances {
		_, e := p.Client(i.Name)
		errors.Panic(e)
	}

	result := &Daemon{
		inventory: o.Inventory,
		pool:      p,
		selection: selection.New(),
		service:   service.New(p, l, r),
	}

	if o.Netbox != nil {
		result.netbox = o.Netbox()
		result.netboxGuard = peer.New(
			gonetboxdConstant.Identity.Name(),
			result.netbox.Address(),
			result.netbox,
			l,
			r,
		)
		result.service.WithNetbox(result.netbox, result.netboxGuard)
		result.promoter = operation_clock.New(
			constant.PromotionClock,
			result.promote(l),
			l,
			r,
			constant.PromoteInterval)
	}

	result.modelContext = model_context.New(
		result.service,
		result.inventory,
		result.selection,
		r,
		t,
		l,
	)
	result.server = server.New(result.service, result.inventory, r, t)

	return result
}
