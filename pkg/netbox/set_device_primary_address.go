package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/netbox-community/go-netbox/v4"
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
		return nil, fmt.Errorf(
			"address %s not assigned to device %s",
			address,
			name,
		)
	}

	q := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	q.SetPrimaryIp4(
		netbox.DeviceWithConfigContextRequestPrimaryIp4{
			Int32: &match.Identifier,
		},
	)

	return c.updateDevice(x, d, q)
}
