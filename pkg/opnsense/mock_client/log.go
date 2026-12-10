package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/log_entry"
)

func (c *Client) Log(
	_ context.Context,
	_ int,
) ([]*log_entry.Entry, error) {
	return nil, c.Failure
}
