package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Devices(x context.Context) ([]*device.Device, error) {
	result, _, e := c.client.DcimAPI.DcimDevicesList(x).Limit(10000).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return device.NewSlice(result.Results), nil
}
