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

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return nil, nil
}
