package layer

import "github.com/funtimecoding/soil/pkg/vfs/warm_forest"

func (l *Layer) Trees() *warm_forest.Forest {
	return l.trees
}
