package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

type Role struct {
	backup    *backup.Service
	inventory *sqlite_instance.Inventory
}
