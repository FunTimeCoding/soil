package workspace

import (
	"github.com/funtimecoding/soil/pkg/source/index/cache"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

type Service struct {
	trees          *warm_forest.Forest
	workspaces     *cache.Cache
	full           bool
	indexDirectory string
}
