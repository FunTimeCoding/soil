package backup_summary

import "github.com/funtimecoding/soil/pkg/relational/types/backup"

func New(
	instance string,
	size int64,
	backups []*backup.Backup,
) *Summary {
	return &Summary{Instance: instance, Size: size, Backups: backups}
}
