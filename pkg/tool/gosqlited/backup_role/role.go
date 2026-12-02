package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
)

type Role struct {
	backup    *backup.Service
	inventory *instance.Inventory
}
