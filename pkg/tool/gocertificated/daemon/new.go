package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/external/repository_publisher"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/option"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/worker/expiry_observer"
)

func New(
	x context.Context,
	o *option.Certificate,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	m *metric.Metric,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	f := o.Forge()
	g := peer.New(constant.ForgePeer, "", f, l, r)
	s := service.New(
		store.New(d),
		g,
		repository_publisher.New(
			f,
			o.Project,
			o.Branch,
			o.AuthorityDirectory,
			o.SecretAuthority,
			o.SecretPath,
		),
		o.Clock,
	)
	result := &Daemon{
		database:     d,
		forge:        f,
		guard:        g,
		observer:     expiry_observer.New(s.Live, constant.GaugeInterval, l, r),
		service:      s,
		modelContext: model_context.New(s, r, t, l),
		web:          web.New(s, r),
	}
	m.Registry().MustRegister(result.observer)

	if o.Atlas != nil {
		result.addAtlas(o, l, r, m)
	}

	if o.Vault != nil {
		result.addVault(o, l, r)
	}

	result.server = server.New(result.service, r, t)

	return result
}
