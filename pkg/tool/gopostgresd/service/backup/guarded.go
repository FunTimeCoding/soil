package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
)

func guarded(
	x context.Context,
	p *instance_client.Client[face.PostgresClient],
	sql string,
	a ...any,
) (*result.Result, error) {
	v, e := instance_client.Guarded(
		x,
		p,
		func(y context.Context, c face.PostgresClient) (*result.Result, error) {
			return c.Query(y, sql, a...)
		},
	)

	if e != nil {
		return nil, plain(x, e)
	}

	return v, nil
}
