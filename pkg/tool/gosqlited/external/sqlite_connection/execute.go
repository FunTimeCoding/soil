package sqlite_connection

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_connection/refusal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/execution"
)

func (c *Connection) Execute(
	x context.Context,
	sql string,
	limit int,
) (*execution.Execution, error) {
	held, e := c.writing.Conn(x)

	if e != nil {
		return nil, refusal.Classify(fmt.Errorf("connect: %w", e))
	}

	defer errors.LogClose(held)
	settled := context.WithoutCancel(x)
	before, f := totalChanges(settled, held)

	if f != nil {
		return nil, refusal.Classify(f)
	}

	result, g := scanLimited(x, held, sql, limit)
	rolledBack := rollbackOpen(settled, held)

	if g != nil {
		return nil, refusal.Classify(g)
	}

	after, h := totalChanges(settled, held)

	if h != nil {
		return nil, refusal.Classify(h)
	}

	result.Changed = after - before
	result.RolledBack = rolledBack

	return result, nil
}
