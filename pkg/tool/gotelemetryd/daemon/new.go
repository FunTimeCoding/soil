package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/metric/issue_collector"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/option"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/server"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/issue"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/usage"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/store"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/web"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/webhook"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	x context.Context,
	o *option.Telemetry,
	l *logger.Logger,
	r face.Reporter,
	g *prometheus.Registry,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	s := store.New(d)
	u := usage.New(s, o.Clock, r)
	i := issue.New(s, o.Clock)
	result := &Daemon{
		database:     d,
		collector:    issue_collector.New(i.Counts),
		modelContext: model_context.New(u, i, r, u, l),
		web:          web.New(u, i, r),
		webhook:      webhook.New(i, l, metric.New(g)),
		server:       server.New(u, r, u),
	}
	g.MustRegister(result.collector)

	return result
}
