package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/instance"
)

type Role struct {
	backup    *backup.Service
	inventory *instance.Inventory
}
