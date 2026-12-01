package vocabulary

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func cacheDirectory(home string) string {
	return filepath.Join(
		system.StorageDirectory(home, "soil", false),
		"anthropic",
	)
}
