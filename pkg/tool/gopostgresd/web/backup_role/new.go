package backup_role

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/instance"
)

func New(
	b *backup.Service,
	i *instance.Inventory,
) *Role {
	return &Role{backup: b, inventory: i}
}
