package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

func (s *Service) restored(
	x context.Context,
	i *postgres_instance.Instance,
	p *instance_client.Client[face.PostgresClient],
	database string,
	path string,
	clean bool,
) error {
	return p.Guard().Write(
		x,
		func(y context.Context) error {
			z, cancel := context.WithTimeout(y, constant.RestoreTimeout)
			defer cancel()

			return s.dump.Restore(z, i, database, path, clean)
		},
	)
}
