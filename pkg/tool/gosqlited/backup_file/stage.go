package backup_file

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func Stage(
	backup string,
	store string,
	wal bool,
) error {
	staged := join.Empty(store, constant.RestoringExtension)

	if e := swap(backup, store, staged, wal); e != nil {
		return errors.Join(e, removeIfPresent(staged))
	}

	return nil
}
