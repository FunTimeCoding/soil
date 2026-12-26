package backup

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"github.com/jackc/pgx/v5"
)

func (s *Service) restoreCopy(
	x context.Context,
	i *postgres_instance.Instance,
	p *instance_client.Client[face.PostgresClient],
	target string,
	path string,
) error {
	existing, e := guarded(x, p, constant.DatabaseExistsQuery, target)

	if e != nil {
		return e
	}

	if len(existing.Rows) > 0 {
		return conflict.Format(constant.DatabaseTaken, target)
	}

	if _, f := guarded(
		x,
		p,
		fmt.Sprintf(
			constant.CreateDatabaseStatement,
			pgx.Identifier{target}.Sanitize(),
		),
	); f != nil {
		return f
	}

	return s.restored(x, i, p, target, path, false)
}
