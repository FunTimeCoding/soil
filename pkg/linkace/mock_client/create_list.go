package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
)

func (c *Client) CreateList(
	_ context.Context,
	_ string,
	_ string,
) (*list.List, error) {
	return nil, c.Failure
}
