package mock_client

import (
	"context"
	"slices"
	"time"
)

func (c *Client) DeleteSnapshot(
	_ context.Context,
	snapshot time.Time,
) error {
	if e := c.failures.Caller(); e != nil {
		return e
	}

	c.snapshots = slices.DeleteFunc(c.snapshots, snapshot.Equal)

	return nil
}
