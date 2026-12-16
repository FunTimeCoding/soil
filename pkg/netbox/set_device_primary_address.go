package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) SetDevicePrimaryAddress(
	x context.Context,
	name string,
	address string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	addresses, f := c.DeviceAddresses(x, name)

	if f != nil {
		return nil, f
	}

	match := internet_address.Find(addresses, address)

	if match == nil {
		return nil, validation.New(
			"address %s not assigned to device %s",
			address,
			name,
		)
	}

	q := netbox.NewPatchedWritableDeviceRequest()
	q.SetPrimaryIp4(match.Identifier)

	return c.updateDevice(x, d, q)
}
