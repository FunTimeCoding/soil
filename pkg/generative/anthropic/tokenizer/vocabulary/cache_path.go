package vocabulary

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func cachePath(home string) string {
	return filepath.Join(
		system.StorageDirectory(home, "soil", false),
		"anthropic",
		"tokenizer.json",
	)
}
