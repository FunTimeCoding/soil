package limit_recorder

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/log_entry"
)

func (c *Client) Log(
	_ context.Context,
	limit int,
) ([]*log_entry.Entry, error) {
	c.limit = limit

	return nil, nil
}
