package catalog

import (
	"context"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
)

func (s *Service) guarded(
	x context.Context,
	instance string,
	sql string,
	a ...any,
) (*result.Result, error) {
	p, e := s.pool.Client(instance)

	if e != nil {
		return nil, e
	}

	v, e := instance_client.Guarded(
		x,
		p,
		func(y context.Context, c face.PostgresClient) (*result.Result, error) {
			return c.Query(y, sql, a...)
		},
	)

	if e != nil {
		return nil, ours(x, e)
	}

	return v, nil
}
