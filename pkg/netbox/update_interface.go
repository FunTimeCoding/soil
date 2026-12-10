package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/integers64"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/netbox-community/go-netbox/v4"
	"net"
)

func (c *Client) UpdateInterface(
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

	i, f := c.DeviceInterface(x, d, name)

	if f != nil {
		return nil, f
	}

	var assigned bool

	if p.ObjectType == constant.InterfaceAddress {
		if integers64.To32(p.ObjectIdentifier) == i.Identifier {
			assigned = true
		}
	}

	if !assigned {
		_, g := c.AssignPhysicalToInterface(x, p, i)

		if g != nil {
			return nil, g
		}
	}

	v := netbox.NewBriefDeviceRequest()
	v.SetName(d.Name)
	q := netbox.NewWritableInterfaceRequest(
		netbox.BriefDeviceRequestAsBriefInterfaceRequestDevice(v),
		name,
		t,
	)
	q.SetPrimaryMacAddress(
		netbox.BriefMACAddressRequestAsInterfaceRequestPrimaryMacAddress(
			netbox.NewBriefMACAddressRequest(h.String()),
		),
	)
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
