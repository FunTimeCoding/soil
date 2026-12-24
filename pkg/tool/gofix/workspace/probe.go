package workspace

import "github.com/funtimecoding/soil/pkg/vfs/layer"

func (w *Workspace) Probe(f func()) []string {
	parent, allowed := w.layer, w.allowed
	w.layer, w.allowed = layer.Child(parent), nil
	defer func() { w.layer, w.allowed = parent, allowed }()
	f()

	return w.layer.Paths()
}
