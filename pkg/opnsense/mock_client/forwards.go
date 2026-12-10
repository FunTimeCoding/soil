package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/forward"
)

func (c *Client) Forwards(
	_ context.Context,
	_ string,
) ([]*forward.Forward, error) {
	return nil, c.Failure
}
