package layer_tree

import "github.com/funtimecoding/soil/pkg/vfs/layer"

type Tree struct {
	layer *layer.Layer
	root  string
}
