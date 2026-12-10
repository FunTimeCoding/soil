package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
)

func (c *Client) Search(
	_ context.Context,
	_ string,
) ([]*link.Link, error) {
	return nil, c.Failure
}
