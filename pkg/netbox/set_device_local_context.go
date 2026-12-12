package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) SetDeviceLocalContext(
	x context.Context,
	name string,
	payload map[string]any,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableDeviceRequest()
	q.SetLocalContextData(localContext(payload))

	return c.updateDevice(x, d, q)
}
