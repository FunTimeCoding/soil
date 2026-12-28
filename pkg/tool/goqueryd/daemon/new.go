package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/option"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/server"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/service"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/web"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	x context.Context,
	o *option.Query,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	d := connection.New(l, o.LitePath)
	migrate.AutoMigrate(x, d)
	m := o.Embedder()
	result := &Daemon{
		database: d,
		embedder: m,
		guard:    peer.New(constant.EmbedderPeer, o.EmbedTarget, m, l, r),
		reranker: o.Reranker(),
		counter:  o.EmbedCounter(),
	}
	result.service = service.New(
		o.EmbedModel,
		store.New(d, o.EmbedModel),
		m,
		result.guard,
		result.reranker,
		result.counter,
	)
	result.modelContext = model_context.New(result.service, r, t, l)
	result.web = web.New(result.service, r)
	result.clock = operation_clock.New(
		constant.MaintenanceClock,
		metric.New(y).Pruning(result.service.Maintain),
		l,
		r,
		constant.MaintainInterval)
	result.server = server.New(result.service, r, t)

	return result
}
