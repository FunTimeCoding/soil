package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) updateDevice(
	x context.Context,
	d *device.Device,
	q *netbox.PatchedWritableDeviceWithConfigContextRequest,
) (*device.Device, error) {
	result, _, e := c.client.DcimAPI.DcimDevicesPartialUpdate(
		x,
		d.Identifier,
	).PatchedWritableDeviceWithConfigContextRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return device.New(result), nil
}
