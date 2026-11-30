package workspace

import "github.com/funtimecoding/soil/pkg/source/layer"

func New(
	diff bool,
	roots ...string,
) *Workspace {
	return &Workspace{
		diff:  diff,
		roots: roots,
		layer: layer.New(nil, roots...),
	}
}
