package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	backupStore "github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/backup_role"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/option"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/web"
)

func New(
	o *option.Lite,
	r face.Reporter,
) *Daemon {
	p := pool.New(o.Inventory, o.Connect)

	for _, i := range o.Inventory.Instances {
		_, e := p.Client(i.Name)
		errors.PanicOnError(e)
	}

	b := backup.New(
		o.Inventory,
		p,
		backupStore.New(o.BackupDirectory, constant.BackupExtension),
		o.Holders,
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
