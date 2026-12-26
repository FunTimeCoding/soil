package catalog

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

func New(
	p *pool.Pool[sqlite_instance.Instance, *sqlite_instance.Instance, face.Connection],
) *Service {
	return &Service{pool: p}
}
