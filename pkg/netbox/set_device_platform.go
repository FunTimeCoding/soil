package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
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

	q := netbox.NewPatchedWritableDeviceRequest()
	q.SetPlatform(p.Identifier)

	return c.updateDevice(x, d, q)
}
