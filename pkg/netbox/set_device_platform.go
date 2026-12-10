package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) SetDevicePlatform(
	x context.Context,
	name string,
	platformName string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	p, f := c.Platform(x, platformName)

	if f != nil {
		return nil, f
	}

	q := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	q.SetPlatform(netbox.DeviceTypeRequestDefaultPlatform{Int32: &p.Identifier})

	return c.updateDevice(x, d, q)
}
