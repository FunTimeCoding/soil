package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
)

type Role struct {
	backup    *backup.Service
	inventory *instance.Inventory
}
