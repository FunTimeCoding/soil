package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/option"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/server"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/service"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/socket_watcher"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/topic_runner"
	"github.com/funtimecoding/soil/pkg/watch/notifier"
)

func New(
	x context.Context,
	o *option.Mattermost,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	s := store.New(d)
	m := o.Mattermost()
	g := peer.New(constant.MattermostPeer, m.Host(), m, l, r)
	v := service.New(s, m, g, l, r, o.DebounceWindow, o.PurgeWindow)
	result := &Daemon{
		database:   d,
		mattermost: m,
		guard:      g,
		service:    v,
	}

	if c := o.Connector(); c != nil {
		result.connector = c
		result.rosterGuard = peer.New(constant.RosterPeer, c.Address(), c, l, r)
		result.watcher = socket_watcher.New(m, g, s, l, r).WithBackoff(
			o.ReconnectMinimum,
			o.ReconnectMaximum,
		).WithFlush(v.FlushDrained)
		v.WithSubscription(
			notifier.New(c, constant.Identity.Name(), result.rosterGuard),
			result.watcher,
		)
		result.clocks = append(
			result.clocks,
			operation_clock.New(
				constant.FlushClock,
				v.FlushDue,
				l,
				r,
				o.FlushInterval,
			),
			operation_clock.New(
				constant.PurgeClock,
				v.Purge,
				l,
				r,
				o.PurgeInterval,
			),
		)
	}

	if o.Monitor.Enabled {
		result.topics = topic_runner.New(m, g, o.Monitor, l, r)
		v.WithMonitor(result.topics)
	}

	result.modelContext = model_context.New(v, r, t, l)
	result.server = server.New(result.service, r, t)

	return result
}
