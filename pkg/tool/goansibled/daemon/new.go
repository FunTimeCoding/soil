package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/metric/pause_collector"
	"github.com/funtimecoding/soil/pkg/provision/metric/success_collector"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/provision/server"
	provisionStore "github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/reaper"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/option"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/service"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	x context.Context,
	o *option.Ansible,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	s := provisionStore.New(d, constant.RunsTable)
	errors.Panic(s.AbandonRunning(x))
	p := reaper.New(r, y)
	v := store.New(d)
	pauses := pause_store.New(d, constant.PauseTable)
	result := &Daemon{
		database: d,
		reaper:   p,
		runner:   apply_runner.New(o, s, pauses, v, l, r, p),
	}
	result.success = success_collector.New(s, result.runner.Scopes)
	y.MustRegister(pause_collector.New(result.runner), result.success)

	if o.Inventory != nil {
		c := o.Inventory()
		result.inventory = c
		result.inventoryGuard = peer.New(
			join.Colon(constant.InventoryPeer, c.Address()),
			c.Address(),
			c,
			l,
			r,
		)
		result.runner.WithInventory(guardedInventory(c, result.inventoryGuard))
	}

	result.service = service.New(s, v, result.runner)
	result.server = server.New(result.service, r, t)
	result.modelContext = model_context.New(result.service, r, t, l)

	return result
}
