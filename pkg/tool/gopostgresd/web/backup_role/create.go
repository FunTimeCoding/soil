package backup_role

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/backup"
)

func (r *Role) Create(
	x context.Context,
	instance string,
) (*backup.Backup, error) {
	return r.backup.Create(x, instance)
}
