package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
)

func New(
	b *backup.Service,
	i *instance.Inventory,
) *Role {
	return &Role{backup: b, inventory: i}
}
