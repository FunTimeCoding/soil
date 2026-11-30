package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func DefaultDirectory(home string) string {
	return filepath.Join(
		system.StorageDirectory(home, constant.StorageName, true),
		constant.IndexDirectory,
	)
}
