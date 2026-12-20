package backup_role

import "github.com/funtimecoding/soil/pkg/relational/types/backup"

func (r *Role) List(instance string) ([]*backup.Backup, error) {
	return r.backup.List(instance)
}
