package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	provisionStore "github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/system/reaper"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/service"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner"
	"github.com/prometheus/client_golang/prometheus"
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
	migrate.AutoMigrate(m)
	s := provisionStore.New(m, constant.RunsTable)
	k := reaper.New(o.Reporter, prometheus.NewRegistry())
	k.Start(o.t.Context())
	o.t.Cleanup(k.Close)
	v := store.New(m)
	pauses := pause_store.New(m, constant.PauseTable)
	r := apply_runner.New(p, s, pauses, v, l, o.Reporter, k)

	if p.Inventory != nil {
		c := p.Inventory()
		o.t.Cleanup(c.Close)
		r.WithInventory(c)
	}

	r.Start(o.t.Context())
	o.t.Cleanup(
		func() {
			r.Close()
			<-r.Finished()
		},
	)
	o.runner = r
	o.service = service.New(s, v, r)

	return o.service
}
