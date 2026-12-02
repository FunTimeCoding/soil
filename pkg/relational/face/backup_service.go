package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/backup"
	"github.com/funtimecoding/soil/pkg/relational/types/restore_target"
)

type BackupService interface {
	Instances() []string
	StoreSize(
		x context.Context,
		instance string,
	) (int64, error)
	List(instance string) ([]*backup.Backup, error)
	Create(
		x context.Context,
		instance string,
	) (*backup.Backup, error)
	Delete(
		instance string,
		name string,
	) error
	Restore(
		x context.Context,
		instance string,
		name string,
		target string,
	) (string, error)
	RestoreTargets() []*restore_target.Target
}
