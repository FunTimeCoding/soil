package sqlite_connection

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_connection/refusal"
)

func (c *Connection) Query(
	x context.Context,
	sql string,
	a ...any,
) (*result.Result, error) {
	rows, e := c.reading.QueryContext(x, sql, a...)

	if e != nil {
		return nil, refusal.Classify(fmt.Errorf("query: %w", e))
	}

	defer errors.LogClose(rows)
	v, f := scanRows(rows)

	if f != nil {
		return nil, refusal.Classify(f)
	}

	return v, nil
}
