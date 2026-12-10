package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
)

func (c *Client) ListLinks(context.Context, int) ([]*link.Link, error) {
	return nil, c.Failure
}
