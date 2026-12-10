package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) Sites(context.Context) ([]*site.Site, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
