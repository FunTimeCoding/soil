package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
)

func (c *Client) Tags(context.Context) ([]*tag.Tag, error) {
	return nil, c.Failure
}
