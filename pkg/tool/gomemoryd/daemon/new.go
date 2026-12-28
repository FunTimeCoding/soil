package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/option"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/server"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/service"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/web"
	goquerydConstant "github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	x context.Context,
	o *option.Memory,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	d := connection.New(l, o.LitePath)
	migrate.AutoMigrate(x, d)
	q := o.Query()
	result := &Daemon{
		database: d,
		query:    q,
		guard: peer.New(
			goquerydConstant.Identity.Name(),
			q.Address(),
			q,
			l,
			r,
		),
		hiddenTag: o.HiddenTag,
	}
	result.service = service.New(
		store.New(d),
		q,
		result.guard,
		metric.New(y),
		o.HiddenTag,
		o.ReferenceRoot,
		o.Home,
		o.Clock,
		r,
	)
	result.modelContext = model_context.New(result.service, r, t, l)
	result.web = web.New(result.service, r)
	result.clock = operation_clock.New(
		constant.ReconciliationClock,
		result.service.Reconcile,
		l,
		r,
		constant.ReconcileInterval)
	result.server = server.New(result.service, result.hiddenTag, r, t)

	return result
}
