package service_tester

import (
	backupStore "github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
)

func (o *Tester) Backup() *backup.Service {
	o.t.Helper()

	if o.backup == nil {
		o.backup = backup.New(
			o.Inventory(),
			o.peers(),
			backupStore.New(o.Directory, constant.BackupExtension),
			o.Dump,
			Now,
		)
	}

	return o.backup
}
