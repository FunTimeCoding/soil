package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/netbox-community/go-netbox/v4"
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

	q := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	q.SetDeviceType(
		netbox.DeviceBayTemplateRequestDeviceType{Int32: &t.Identifier},
	)

	return c.updateDevice(x, d, q)
}
