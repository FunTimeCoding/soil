package warm_forest

import "github.com/funtimecoding/soil/pkg/vfs/warm_tree"

func New() *Forest {
	return &Forest{
		trees:   make(map[string]*warm_tree.Tree),
		changed: make(map[string]map[string]uint64),
	}
}
