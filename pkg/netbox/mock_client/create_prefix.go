package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) CreatePrefix(
	_ context.Context,
	_ string,
	_ *site.Site,
	_ string,
) (*prefix.Prefix, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
