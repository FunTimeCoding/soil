package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
)

type PostgresClient interface {
	Close()
	Query(
		x context.Context,
		sql string,
		a ...any,
	) (*result.Result, error)
	Reachable(x context.Context) error
}
