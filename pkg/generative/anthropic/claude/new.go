package claude

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func New(home string) *Client {
	return NewDirectory(
		filepath.Join(
			system.StorageDirectory(home, "goclauded", false),
			"session",
		),
	)
}
