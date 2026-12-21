package sqlite_connection

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/execution"
)

func scanLimited(
	x context.Context,
	c *sql.Conn,
	statement string,
	limit int,
) (*execution.Execution, error) {
	rows, e := c.QueryContext(x, statement)

	if e != nil {
		return nil, fmt.Errorf("query: %w", e)
	}

	defer errors.LogClose(rows)
	columns, f := rows.Columns()

	if f != nil {
		return nil, fmt.Errorf("columns: %w", f)
	}

	values := [][]any{}
	truncated := false

	for rows.Next() {
		if len(values) == limit {
			truncated = true

			break
		}

		v, g := scanRow(rows, len(columns))

		if g != nil {
			return nil, g
		}

		values = append(values, v)
	}

	if h := rows.Err(); h != nil {
		return nil, fmt.Errorf("rows: %w", h)
	}

	return execution.New(columns, values, truncated), nil
}
