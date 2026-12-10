package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
)

func (c *Client) UpdateTag(
	_ context.Context,
	_ int,
	_ map[string]any,
) (*tag.Tag, error) {
	return nil, c.Failure
}
