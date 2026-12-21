package sqlite_connection

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_connection/refusal"
)

func (c *Connection) JournalMode(x context.Context) (string, error) {
	var result string

	if e := c.reading.QueryRowContext(
		x,
		constant.JournalModeQuery,
	).Scan(&result); e != nil {
		return "", refusal.Classify(fmt.Errorf("read journal mode: %w", e))
	}

	return result, nil
}
