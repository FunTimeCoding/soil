package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/option"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/service"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/web"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/worker/intent_observer"
)

func New(
	x context.Context,
	o *option.Netbox,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	m *metric.Metric,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	c := o.Source(m.Upstream(constant.Identity))
	g := peer.New(constant.NetBoxPeer, c.Address(), c, l, r)
	result := &Daemon{
		database: d,
		client:   c,
		guard:    g,
		service:  service.New(store.New(d), c, g),
	}
	result.server = server.New(result.service, r, t)
	result.modelContext = model_context.New(result.service, r, t, l)
	result.web = web.New(result.service, r)

	if o.PowerIntent {
		result.service.WithPowerIntent()
		result.observer = intent_observer.New(
			result.service.Intents,
			constant.IntentInterval,
			l,
			r,
		)
		m.Registry().MustRegister(result.observer)
	}

	return result
}
