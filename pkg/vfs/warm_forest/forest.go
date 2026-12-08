package warm_forest

import (
	"github.com/funtimecoding/soil/pkg/vfs/warm_tree"
	"sync"
)

type Forest struct {
	lock       sync.Mutex
	refreshing sync.Mutex
	trees      map[string]*warm_tree.Tree
	generation uint64
	changed    map[string]map[string]uint64
}
