package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/execution"
)

type Connection interface {
	Close()
	Execute(
		x context.Context,
		sql string,
		limit int,
	) (*execution.Execution, error)
	JournalMode(x context.Context) (string, error)
	Query(
		x context.Context,
		sql string,
		a ...any,
	) (*result.Result, error)
	Snapshot(
		x context.Context,
		path string,
	) error
}
