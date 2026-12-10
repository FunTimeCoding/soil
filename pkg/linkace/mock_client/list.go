package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
)

func (c *Client) List(
	_ context.Context,
	_ string,
) (*list.List, error) {
	return nil, c.Failure
}
