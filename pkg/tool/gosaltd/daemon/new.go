package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/metric/pause_collector"
	"github.com/funtimecoding/soil/pkg/provision/metric/success_collector"
	"github.com/funtimecoding/soil/pkg/provision/migrate"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/provision/server"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/system/reaper"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/option"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/service"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/worker/apply_runner"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	x context.Context,
	o *option.Salt,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x), constant.RunsTable)
	s := store.New(d, constant.RunsTable)
	errors.Panic(s.AbandonRunning(x))
	migrate.AutoMigratePause(d.WithContext(x), constant.PauseTable)
	pauses := pause_store.New(d, constant.PauseTable)
	p := reaper.New(r, y)
	c := o.Master()
	g := peer.New(constant.SaltPeer, c.Address(), c, l, r)
	result := &Daemon{
		database: d,
		reaper:   p,
		salt:     c,
		guard:    g,
		runner:   apply_runner.New(o, s, pauses, l, r, p, c, g),
	}
	result.success = success_collector.New(
		s,
		func() []string { return []string{constant.EveryMinion} },
	)
	y.MustRegister(pause_collector.New(result.runner), result.success)
	result.service = service.New(s, result.runner, c, g)
	result.server = server.New(result.service, r, t)
	result.modelContext = model_context.New(result.service, r, t, l)

	return result
}
