package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
)

func (c *Client) Lists(context.Context) ([]*list.List, error) {
	return nil, c.Failure
}
