package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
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

	q := netbox.NewPatchedWritableDeviceRequest()
	q.SetStatus(netbox.BulkDeviceRequestStatus(status))

	return c.updateDevice(x, d, q)
}
