package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/provision/migrate"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/system/reaper"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/service"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/apply_runner"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/lock_observer"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func (o *Tester) Service() *service.Service {
	o.t.Helper()

	if o.service != nil {
		return o.service
	}

	p := o.Option
	l := logger.New(o.t.Context())
	m := relational.Open(l, p.PostgresLocator, p.LitePath)
	o.t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m, constant.RunsTable)
	s := store.New(m, constant.RunsTable)
	migrate.AutoMigratePause(m, constant.PauseTable)
	pauses := pause_store.New(m, constant.PauseTable)
	k := reaper.New(o.Reporter, prometheus.NewRegistry())
	k.Start(o.t.Context())
	o.t.Cleanup(k.Close)
	c := p.Cluster()
	var b *lock_observer.Observer

	if c != nil {
		b = lock_observer.New(
			func(x context.Context) (*lease.Lease, error) {
				return c.Lease(x, p.StateNamespace, p.StateLease)
			},
			time.Hour,
			l,
			o.Reporter,
		)
		o.t.Cleanup(b.Close)
	}

	r := apply_runner.New(
		p,
		s,
		pauses,
		l,
		o.Reporter,
		k,
		prometheus.NewRegistry(),
		c,
		b,
		nil,
	)
	r.Start(o.t.Context())
	o.t.Cleanup(
		func() {
			r.Close()
			<-r.Finished()
		},
	)
	o.service = service.New(s, r)
	o.awaitApply()

	return o.service
}
