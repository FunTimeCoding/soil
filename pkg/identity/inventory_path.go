package identity

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"path/filepath"
)

func (t *Tool) InventoryPath(home string) string {
	return filepath.Join(
		t.StorageDirectory(home, false),
		join.Empty(soil.InventoryName, soil.MarkupExtension),
	)
}
