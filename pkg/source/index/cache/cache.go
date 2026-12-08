package cache

import (
	"github.com/funtimecoding/soil/pkg/source/index/kind"
	"github.com/funtimecoding/soil/pkg/source/types/cache_entry"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"sync"
)

type Cache struct {
	directory string
	trees     *warm_forest.Forest
	kinds     []*kind.Kind
	lock      sync.Mutex
	entries   map[string]*cache_entry.Entry
}
