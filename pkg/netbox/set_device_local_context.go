package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/netbox-community/go-netbox/v4"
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

	q := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	q.SetLocalContextData(localContext(payload))

	return c.updateDevice(x, d, q)
}
