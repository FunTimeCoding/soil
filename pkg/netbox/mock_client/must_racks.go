package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
)

func (c *Client) MustRacks(x context.Context) []*rack.Rack {
	result, e := c.Racks(x)
	errors.PanicOnError(e)

	return result
}
