package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/pool"
)

func (c *Client) Pools(
	_ context.Context,
	_ string,
) ([]*pool.Pool, error) {
	return nil, c.Failure
}
