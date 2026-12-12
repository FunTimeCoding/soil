package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"net"
)

func (c *Client) CreateInterfacePhysical(
	x context.Context,
	d *device.Device,
	name string,
	t netbox.BulkInterfaceRequestType,
	h net.HardwareAddr,
) (*network.Interface, error) {
	p, e := c.EnsurePhysical(x, h)

	if e != nil {
		return nil, e
	}

	i, f := c.createInterfaceWriteable(
		x,
		netbox.NewWritableInterfaceRequest(d.Identifier, name, t),
	)

	if f != nil {
		return nil, f
	}

	_, g := c.AssignPhysicalToInterface(x, p, i)

	if g != nil {
		return nil, g
	}

	return c.UpdateInterface(x, d, name, t, h)
}
