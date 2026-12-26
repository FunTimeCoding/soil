package change_sink

import "github.com/funtimecoding/soil/pkg/vfs/layer"

func New(
	root string,
	l *layer.Layer,
) *Sink {
	return &Sink{root: root, layer: l}
}
