package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
)

func (c *Client) UpdateList(
	_ context.Context,
	_ int,
	_ map[string]any,
) (*list.List, error) {
	return nil, c.Failure
}
