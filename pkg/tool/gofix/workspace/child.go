package workspace

import "github.com/funtimecoding/soil/pkg/vfs/layer"

func Child(
	parent *layer.Layer,
	diff bool,
) *Workspace {
	return &Workspace{
		diff:    diff,
		stacked: true,
		roots:   parent.Roots(),
		layer:   layer.Child(parent),
		tags:    map[string][]string{},
	}
}
