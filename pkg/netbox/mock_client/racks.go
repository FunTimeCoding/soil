package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
)

func (c *Client) Racks(context.Context) ([]*rack.Rack, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return c.racks, nil
}
