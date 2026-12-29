package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/metric/pipeline_collector"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/option"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/service"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/store"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/web"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	x context.Context,
	o *option.Gitlab,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	p := pool.New(o.Inventory, instanceClientBuilder(o, l, r))

	for _, i := range o.Inventory.Instances {
		_, e := p.Client(i.Name)
		errors.Panic(e)
	}

	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	s := service.New(p, o.Inventory, o.StaleAge, o.Page)
	result := &Daemon{
		inventory: o.Inventory,
		pool:      p,
		selection: selection.New(),
		service:   s,
		web:       web.New(s, o.Inventory, r),
		refresh: operation_clock.New(
			constant.RefreshClock,
			s.Refresh,
			l,
			r,
			constant.PollInterval).
			WithPace(s.PollInterval),
		database: d,
		clocks: []*operation_clock.Clock{
			operation_clock.New(
				constant.StalePollClock,
				s.RefreshStaleRequests,
				l,
				r,
				constant.StaleInterval,
			),
		},
	}
	y.MustRegister(pipeline_collector.New(s.Entries))

	if o.MergeLabel != "" {
		s.WithDelayedMerge(o.MergeLabel, constant.DelayedMergeAge, l)
		result.clocks = append(
			result.clocks,
			operation_clock.New(
				constant.DelayedMergeClock,
				s.MergeDelayed,
				l,
				r,
				constant.DelayedMergeInterval,
			),
		)
	}

	if c := o.Connector(); c != nil {
		result.connector = c
		result.rosterGuard = peer.New(constant.RosterPeer, c.Address(), c, l, r)
		s.WithWatches(store.New(d), c, result.rosterGuard, l, r)
		result.clocks = append(
			result.clocks,
			operation_clock.New(
				constant.WatchPollClock,
				s.PollWatches,
				l,
				r,
				o.WatchInterval,
			),
			operation_clock.New(
				constant.RosterSweepClock,
				s.SweepRoster,
				l,
				r,
				o.SweepInterval,
			),
		)
	}

	result.modelContext = model_context.New(
		s,
		result.inventory,
		result.selection,
		r,
		t,
		l,
	)

	return result
}
