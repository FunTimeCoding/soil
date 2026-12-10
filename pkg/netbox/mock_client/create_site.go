package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) CreateSite(
	_ context.Context,
	_ string,
) (*site.Site, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
