package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/netbox-community/go-netbox/v4"
	"net"
)

func (c *Client) CreateInterfacePhysical(
	x context.Context,
	d *device.Device,
	name string,
	t netbox.InterfaceTypeValue,
	h net.HardwareAddr,
) (*network.Interface, error) {
	p, e := c.EnsurePhysical(x, h)

	if e != nil {
		return nil, e
	}

	v := netbox.NewBriefDeviceRequest()
	v.SetName(d.Name)
	i, f := c.createInterfaceWriteable(
		x,
		netbox.NewWritableInterfaceRequest(
			netbox.BriefDeviceRequestAsBriefInterfaceRequestDevice(v),
			name,
			t,
		),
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
