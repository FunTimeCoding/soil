package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"net"
)

func (c *Client) MustPhysicalAddress(
	x context.Context,
	a net.HardwareAddr,
) *physical_address.Address {
	result, e := c.PhysicalAddress(x, a)
	errors.PanicOnError(e)

	return result
}
