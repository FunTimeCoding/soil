package layer_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"path/filepath"
)

func New(
	l *layer.Layer,
	root string,
) *Tree {
	return &Tree{layer: l, root: filepath.Clean(root)}
}
