package backup_summary

import "github.com/funtimecoding/soil/pkg/relational/types/backup"

type Summary struct {
	Instance string
	Size     int64
	Backups  []*backup.Backup
	Failure  string
}
