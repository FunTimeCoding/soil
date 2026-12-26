package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

func New(
	b *backup.Service,
	i *sqlite_instance.Inventory,
) *Role {
	return &Role{backup: b, inventory: i}
}
