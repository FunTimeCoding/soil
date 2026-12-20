package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/instance"
)

type Role struct {
	backup    *backup.Service
	inventory *instance.Inventory
}
