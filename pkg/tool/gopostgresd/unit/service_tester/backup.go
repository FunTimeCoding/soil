package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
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
			backupStore.New(
				o.Directory,
				constant.BackupExtension,
			).WithKeep(o.Keep),
			o.Dump,
			Now,
			logger.New(o.t.Context()),
		)
	}

	return o.backup
}
