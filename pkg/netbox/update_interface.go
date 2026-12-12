package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"net"
)

func (c *Client) UpdateInterface(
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

	i, f := c.DeviceInterface(x, d, name)

	if f != nil {
		return nil, f
	}

	var assigned bool

	if p.ObjectType == constant.InterfaceAddress {
		if p.ObjectIdentifier == i.Identifier {
			assigned = true
		}
	}

	if !assigned {
		_, g := c.AssignPhysicalToInterface(x, p, i)

		if g != nil {
			return nil, g
		}
	}

	q := netbox.NewWritableInterfaceRequest(d.Identifier, name, t)
	q.SetPrimaryMacAddress(p.Identifier)
	j, h2 := c.DeviceInterface(x, d, name)

	if h2 != nil {
		return nil, h2
	}

	result, _, k := c.client.DcimAPI.DcimInterfacesUpdate(
		x,
		j.Identifier,
	).WritableInterfaceRequest(*q).Execute()

	if k != nil {
		return nil, refusal.Classify(k)
	}

	return network.New(result), nil
}
