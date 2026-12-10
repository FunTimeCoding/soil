package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
)

func (c *Client) CreateTag(
	_ context.Context,
	_ string,
) (*tag.Tag, error) {
	return nil, c.Failure
}
