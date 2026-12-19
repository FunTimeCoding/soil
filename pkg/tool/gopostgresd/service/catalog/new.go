package catalog

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/inventory/instance"
)

func New(
	p *pool.Pool[instance.Instance, *instance.Instance, *instance_client.Client[face.PostgresClient]],
) *Service {
	return &Service{pool: p}
}
