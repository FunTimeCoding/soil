package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	backupStore "github.com/funtimecoding/soil/pkg/relational/backup"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/option"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/server"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/web"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/web/backup_role"
)

func New(
	o *option.Postgres,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	p := pool.New(o.Inventory, instanceClientBuilder(o, l, r))

	for _, i := range o.Inventory.Instances {
		_, e := p.Client(i.Name)
		errors.Panic(e)
	}

	b := backup.New(
		o.Inventory,
		p,
		backupStore.New(
			o.BackupDirectory,
			constant.BackupExtension,
		).WithKeep(o.BackupKeep),
		o.Dump,
		o.Clock,
		l,
	)
	n := selection.New()
	c := catalog.New(p)
	q := query.New(p)
	result := &Daemon{
		inventory: o.Inventory,
		pool:      p,
		selection: n,
		catalog:   c,
		query:     q,
		backup:    b,
		pruner: operation_clock.New(
			constant.BackupPruningClock,
			b.Prune,
			l,
			r,
			relationalConstant.PruneInterval),
		modelContext: model_context.New(c, q, b, o.Inventory, n, r, t, l),
		web:          web.New(backup_role.New(b, o.Inventory), r),
	}
	result.server = server.New(
		result.catalog,
		result.query,
		result.backup,
		result.inventory,
		r,
		t,
	)

	return result
}
