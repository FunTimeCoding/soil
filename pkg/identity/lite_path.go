package identity

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"path/filepath"
)

func (t *Tool) LitePath(home string) string {
	return filepath.Join(
		t.StorageDirectory(home, false),
		join.Empty(t.name, soil.LiteExtension),
	)
}
