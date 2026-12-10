package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"net"
)

func (c *Client) MustCreatePhysical(
	x context.Context,
	a net.HardwareAddr,
	description string,
) *physical_address.Address {
	result, e := c.CreatePhysical(x, a, description)
	errors.PanicOnError(e)

	return result
}
