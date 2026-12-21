package sqlite_connection

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func rollbackOpen(
	x context.Context,
	c *sql.Conn,
) bool {
	_, e := c.ExecContext(x, constant.RollbackStatement)

	return e == nil
}
