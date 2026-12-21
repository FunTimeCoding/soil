package sqlite_connection

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_connection/refusal"
)

func (c *Connection) Snapshot(
	x context.Context,
	path string,
) error {
	if _, e := c.reading.ExecContext(
		x,
		constant.SnapshotStatement,
		path,
	); e != nil {
		return refusal.Classify(fmt.Errorf("snapshot: %w", e))
	}

	return nil
}
