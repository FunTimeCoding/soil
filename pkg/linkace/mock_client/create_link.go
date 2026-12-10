package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
)

func (c *Client) CreateLink(
	_ context.Context,
	_ string,
	_ string,
	_ int,
	_ []string,
) (*link.Link, error) {
	return nil, c.Failure
}
