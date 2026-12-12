package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) SetDeviceDescription(
	x context.Context,
	name string,
	description string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableDeviceRequest()
	q.SetDescription(description)

	return c.updateDevice(x, d, q)
}
