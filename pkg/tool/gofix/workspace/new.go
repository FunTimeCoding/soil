package workspace

import (
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

func New(
	diff bool,
	roots ...string,
) *Workspace {
	return &Workspace{
		diff:  diff,
		roots: roots,
		layer: layer.New(warm_forest.New(), roots...),
		tags:  map[string][]string{},
	}
}
