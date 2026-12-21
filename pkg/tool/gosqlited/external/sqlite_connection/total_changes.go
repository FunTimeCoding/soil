package sqlite_connection

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func totalChanges(
	x context.Context,
	c *sql.Conn,
) (int64, error) {
	var result int64

	if e := c.QueryRowContext(
		x,
		constant.TotalChangesQuery,
	).Scan(&result); e != nil {
		return 0, fmt.Errorf("count changes: %w", e)
	}

	return result, nil
}
