package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) RackDevices(
	x context.Context,
	i int64,
) ([]*device.Device, error) {
	result, _, e := c.client.DcimAPI.DcimDevicesList(x).RackId(
		[]int64{i},
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return device.NewSlice(result.Results), nil
}
