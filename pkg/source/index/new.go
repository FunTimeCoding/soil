package index

import (
	"github.com/funtimecoding/soil/pkg/source/index/kind"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

func New(
	directory string,
	trees *warm_forest.Forest,
	root string,
	kinds ...*kind.Kind,
) *Snapshot {
	return NewWithGraph(
		directory,
		root,
		module_graph.Build(trees, root),
		kinds...,
	)
}
