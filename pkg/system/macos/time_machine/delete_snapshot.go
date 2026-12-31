package time_machine

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"time"
)

func (c *Client) DeleteSnapshot(
	x context.Context,
	snapshot time.Time,
) error {
	name := snapshot.In(time.Local).Format(constant.SnapshotLayout)

	if _, e := start(
		x,
		constant.TimeMachine,
		constant.TimeMachineSnapshotDelete,
		name,
	); e != nil {
		return fmt.Errorf("delete local snapshot %s: %w", name, e)
	}

	return nil
}
