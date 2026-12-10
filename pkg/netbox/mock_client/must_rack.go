package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
)

func (c *Client) MustRack(
	x context.Context,
	n string,
) *rack.Rack {
	result, e := c.Rack(x, n)
	errors.PanicOnError(e)

	return result
}
