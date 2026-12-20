package catalog

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/instance"
)

type Service struct {
	pool *pool.Pool[instance.Instance, *instance.Instance, face.Connection]
}
