package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	provisionFace "github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/provision/metric/pause_collector"
	"github.com/funtimecoding/soil/pkg/provision/metric/success_collector"
	"github.com/funtimecoding/soil/pkg/provision/migrate"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/provision/server"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/reaper"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/option"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/service"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/apply_runner"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/lock_observer"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	x context.Context,
	o *option.Terraform,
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
	p := pause_store.New(d, constant.PauseTable)
	result := &Daemon{
		database:   d,
		reaper:     reaper.New(r, y),
		downstream: o.DownstreamClients(),
	}
	var targets []provisionFace.Downstream

	for _, c := range result.downstream {
		g := peer.New(
			join.Colon(constant.DownstreamPeer, c.Address()),
			c.Address(),
			c,
			l,
			r,
		)
		result.guards = append(result.guards, g)
		targets = append(targets, guarded(c, g))
	}

	k := o.Cluster()

	if k != nil {
		result.lock = lock_observer.New(
			func(y context.Context) (*lease.Lease, error) {
				return k.Lease(y, o.StateNamespace, o.StateLease)
			},
			constant.LockObserveInterval,
			l,
			r,
		)
		y.MustRegister(result.lock)
	}

	result.runner = apply_runner.New(
		o,
		s,
		p,
		l,
		r,
		result.reaper,
		y,
		k,
		result.lock,
		targets,
	)
	result.success = success_collector.New(
		s,
		func() []string { return []string{constant.FullApplyScope} },
	)
	y.MustRegister(pause_collector.New(result.runner), result.success)
	result.service = service.New(s, result.runner)
	result.server = server.New(result.service, r, t)
	result.modelContext = model_context.New(result.service, r, t, l)

	return result
}
