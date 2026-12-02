package catalog

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/inventory/instance"
)

func New(
	p *pool.Pool[instance.Instance, *instance.Instance, face.Connection],
) *Service {
	return &Service{pool: p}
}
