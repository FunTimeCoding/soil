package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/issued_gauge"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/option"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/publish"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web"
)

func New(
	o *option.Certificate,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	m *metric.Metric,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	f := o.Forge()
	g := peer.New(constant.ForgePeer, "", f, l, r)
	s := service.New(
		store.New(d),
		g,
		publish.New(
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
		database: d,
		forge:    f,
		guard:    g,
		gauge: issued_gauge.New(
			s.Live,
			constant.GaugeInterval,
			l,
			m.Registry(),
			r,
		),
		service:      s,
		modelContext: model_context.New(s, r, t, l),
		web:          web.New(s, r),
	}
	result.server = server.New(result.service, r, t)

	return result
}
