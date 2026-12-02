package backup_file

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func removeSidecars(store string) error {
	return errors.Join(
		removeIfPresent(join.Empty(store, constant.WalSuffix)),
		removeIfPresent(join.Empty(store, constant.SharedMemorySuffix)),
	)
}
