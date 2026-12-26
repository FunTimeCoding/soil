package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

func (s *Service) replace(
	x context.Context,
	i *postgres_instance.Instance,
	p *instance_client.Client[face.PostgresClient],
	path string,
) error {
	if e := connected(x, p); e != nil {
		return e
	}

	if f := s.restored(x, i, p, i.Database, path, true); f != nil {
		return f
	}

	s.pool.Forget(i.Name, p)

	return nil
}
