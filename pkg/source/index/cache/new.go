package cache

import (
	"github.com/funtimecoding/soil/pkg/source/index/kind"
	"github.com/funtimecoding/soil/pkg/source/types/cache_entry"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

func New(
	directory string,
	trees *warm_forest.Forest,
	kinds ...*kind.Kind,
) *Cache {
	return &Cache{
		directory: directory,
		trees:     trees,
		kinds:     kinds,
		entries:   make(map[string]*cache_entry.Entry),
	}
}
