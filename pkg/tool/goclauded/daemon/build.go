package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/metric"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/metric/document_collector"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/option"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/cruise"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/decision_queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/document"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/label"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/memory"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/message"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/roster"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/search"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/seed_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/startup"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/transcript"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/usage"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index"
	searchMigrate "github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/session_cache"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/worker/finding_observer"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/worker/seed_watcher"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/worker/transcript_watcher"
	"github.com/prometheus/client_golang/prometheus"
)

func (d *Daemon) build(
	x context.Context,
	o *option.Option,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) {
	n := o.Notifier()
	migrate.AutoMigrate(d.database.WithContext(x))
	s := store.New(d.database, o.Clock)
	searchMigrate.AutoMigrate(x, d.searchDatabase)
	i := search_index.New(d.searchDatabase)
	m := metric.New(y)
	d.label = label.New(s, n)
	d.message = message.New(s, n, o.Clock, m, l)
	d.cruise = cruise.New(s, n, o.Clock)

	if o.ChannelAlways {
		d.message.WithChannelAlways()
		d.cruise.WithDefaultGrace(constant.CruiseGrace)
	}

	d.memory = memory.New(s, d.memoryPeer, d.memoryGuard, d.message, o.Clock, r)
	d.usage = usage.New(s, n, d.browser, o.Clock, l, r)
	d.search = search.New(s, i, o.Harbor)
	d.document = document.New(s, d.query, d.queryGuard, m)
	d.seeds = seed_tracker.New(s, n)

	if o.SeedDirectory != "" {
		d.seedWatcher = seed_watcher.New(d.seeds.Sync, o.SeedDirectory, l, r)
	}

	d.decisions = decision_queue.New(
		s,
		n,
		o.Clock,
		func(x context.Context, session string, body string) error {
			_, e := d.message.SendPulse(
				x,
				session,
				"",
				body,
				constant.DeliveryQueued,
			)

			return e
		},
	)
	y.MustRegister(document_collector.New(d.document.DocumentCounts))
	d.event = event.New(s, d.message, d.memory, d.document, n, o.Clock, r)
	c := o.Claude()
	cache := session_cache.New()
	d.transcript = transcript.New(
		s,
		c,
		cache,
		d.memory,
		i,
		o.Harbor,
		o.Sources,
		o.SessionExportDirectory,
		o.CoverageRoot,
		o.Home,
		o.Clock,
		l,
		r,
	)

	if d.utilization != nil {
		d.usage.WithUtilization(d.utilization, d.utilizationGuard, o.Credential)
	}

	d.session = session.New(
		s,
		d.label,
		d.message,
		d.cruise,
		d.transcript,
		c,
		cache,
		i,
		n,
		o.Clock,
		o.Harbor,
		o.Sources,
	)
	d.roster = roster.New(s, d.message, d.session, cache, n, o.Clock, l)
	d.startup = startup.New(d.roster, d.transcript, d.search)
	d.modelContext = model_context.New(
		d.roster,
		d.label,
		d.message,
		d.cruise,
		d.event,
		d.memory,
		d.usage,
		d.search,
		d.decisions,
		d.seeds,
		r,
		l,
		t,
	)
	d.web = web.New(
		d.roster,
		d.session,
		d.label,
		d.message,
		d.cruise,
		d.event,
		d.transcript,
		d.usage,
		d.search,
		d.decisions,
		d.seeds,
		n,
		r,
		o.MemoryBase,
	)
	d.observer = finding_observer.New(
		d.roster.Findings,
		constant.FindingInterval,
		l,
		r,
	)
	y.MustRegister(d.observer)
	d.watcher = transcript_watcher.New(
		d.startup.Rescan,
		d.transcript.SyncChanged,
		o.Sources,
		o.Harbor,
		l,
		r,
	)
	d.clocks = clocks(
		d.roster,
		d.transcript,
		d.cruise,
		d.memory,
		d.usage,
		d.search,
		d.document,
		d.decisions,
		o,
		l,
		r,
	)
}
