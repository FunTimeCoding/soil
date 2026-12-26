package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

type Role struct {
	backup    *backup.Service
	inventory *postgres_instance.Inventory
}
