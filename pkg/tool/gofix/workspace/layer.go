package workspace

import "github.com/funtimecoding/soil/pkg/vfs/layer"

func (w *Workspace) Layer() *layer.Layer {
	return w.layer
}
