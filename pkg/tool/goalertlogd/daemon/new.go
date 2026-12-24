package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/migrate"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/option"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/server"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/service"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/web"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/worker/alert_observer"
)

func New(
	x context.Context,
	o *option.Log,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	m *metric.Metric,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	a := o.Alertmanager()
	n := notifier.New()
	result := &Daemon{
		database:     d,
		alertmanager: a,
		guard:        peer.New(constant.AlertmanagerPeer, a.Address(), a, l, r),
	}
	result.service = service.New(
		store.New(d),
		a,
		result.guard,
		o.Retention,
		o.Clock,
		n,
	)
	result.modelContext = model_context.New(result.service, r, t, l)
	result.web = web.New(result.service, n)
	result.observer = alert_observer.New(
		result.service.Record,
		constant.PollInterval,
		l,
		r,
	)
	m.Registry().MustRegister(result.observer)
	result.server = server.New(result.service, r, t)

	return result
}
