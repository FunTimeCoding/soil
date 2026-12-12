package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) SetDeviceCustomFields(
	x context.Context,
	name string,
	fields map[string]any,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableDeviceRequest()
	q.SetCustomFields(fields)

	return c.updateDevice(x, d, q)
}
