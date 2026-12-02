package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	backupStore "github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/backup_role"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/option"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/web"
)

func New(
	o *option.Postgres,
	l *logger.Logger,
	r face.Reporter,
) *Daemon {
	p := pool.New(o.Inventory, peeredBuilder(o, l, r))

	for _, i := range o.Inventory.Instances {
		_, e := p.Client(i.Name)
		errors.PanicOnError(e)
	}

	b := backup.New(
		o.Inventory,
		p,
		backupStore.New(o.BackupDirectory, constant.BackupExtension),
		o.Dump,
		o.Clock,
	)

	return &Daemon{
		inventory: o.Inventory,
		pool:      p,
		selection: selection.New(),
		catalog:   catalog.New(p),
		query:     query.New(p),
		backup:    b,
		web:       web.New(backup_role.New(b, o.Inventory), r),
	}
}
