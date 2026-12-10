package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/log_entry"
	"strconv"
)

func (c *Client) Log(
	_ context.Context,
	limit int,
) ([]*log_entry.Entry, error) {
	c.record("Log", strconv.Itoa(limit))

	return nil, c.Failure
}
