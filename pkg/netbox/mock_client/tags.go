package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
)

func (c *Client) Tags(context.Context) ([]*tag.Tag, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
