package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) SetDeviceStatus(
	x context.Context,
	name string,
	status string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	q.SetStatus(netbox.DeviceStatusValue(status))

	return c.updateDevice(x, d, q)
}
