package layer_tree

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"path/filepath"
)

func (t *Tree) absolute(name string) string {
	if name == soil.CurrentDirectory {
		return t.root
	}

	return filepath.Join(t.root, filepath.FromSlash(name))
}
