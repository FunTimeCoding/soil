package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) SitesByName(
	_ context.Context,
	_ string,
) ([]*site.Site, error) {
	return nil, c.Failure
}
