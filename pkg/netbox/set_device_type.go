package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) SetDeviceType(
	x context.Context,
	name string,
	model string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	t, f := c.DeviceType(x, model)

	if f != nil {
		return nil, f
	}

	q := netbox.NewPatchedWritableDeviceRequest()
	q.SetDeviceType(t.Identifier)

	return c.updateDevice(x, d, q)
}
