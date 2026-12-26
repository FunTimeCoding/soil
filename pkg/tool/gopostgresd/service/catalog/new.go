package catalog

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

func New(
	p *pool.Pool[postgres_instance.Instance, *postgres_instance.Instance, *instance_client.Client[face.PostgresClient]],
) *Service {
	return &Service{pool: p}
}
