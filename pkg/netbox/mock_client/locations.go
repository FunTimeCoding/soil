package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/location"
)

func (c *Client) Locations(context.Context) ([]*location.Location, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
