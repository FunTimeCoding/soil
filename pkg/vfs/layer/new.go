package layer

import "github.com/funtimecoding/soil/pkg/vfs/warm_forest"

func New(
	trees *warm_forest.Forest,
	roots ...string,
) *Layer {
	result := empty(nil)
	result.trees = trees
	result.roots = roots
	result.generation = trees.Generation(roots...)

	return result
}
