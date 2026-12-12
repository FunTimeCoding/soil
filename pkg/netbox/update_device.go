package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) updateDevice(
	x context.Context,
	d *device.Device,
	q *netbox.PatchedWritableDeviceRequest,
) (*device.Device, error) {
	result, _, e := c.client.DcimAPI.DcimDevicesPartialUpdate(
		x,
		d.Identifier,
	).PatchedWritableDeviceRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return device.New(result), nil
}
