package inventory

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func DefaultPath(home string) string {
	return filepath.Join(
		system.StorageDirectory(home, constant.StorageName, false),
		"gosourced.yaml",
	)
}
