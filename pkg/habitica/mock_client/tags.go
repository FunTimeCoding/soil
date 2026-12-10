package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/tag"
)

func (c *Client) Tags(context.Context) ([]*tag.Tag, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.tags, nil
}
