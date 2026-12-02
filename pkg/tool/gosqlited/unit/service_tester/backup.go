package service_tester

import (
	backupStore "github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
)

func (o *Tester) Backup() *backup.Service {
	o.t.Helper()

	if o.backup == nil {
		o.backup = backup.New(
			o.Inventory(),
			o.connections(),
			backupStore.New(o.BackupDirectory, constant.BackupExtension),
			o.Held,
			o.Now,
		)
	}

	return o.backup
}
