package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
)

func (c *Client) UpdateLink(
	_ context.Context,
	_ int,
	_ map[string]any,
) (*link.Link, error) {
	return nil, c.Failure
}
