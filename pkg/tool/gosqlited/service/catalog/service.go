package catalog

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

type Service struct {
	pool *pool.Pool[sqlite_instance.Instance, *sqlite_instance.Instance, face.Connection]
}
