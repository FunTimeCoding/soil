package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) TagDevices(
	x context.Context,
	s string,
) ([]*device.Device, error) {
	result, _, e := c.client.DcimAPI.DcimDevicesList(x).Limit(1000).Tag(
		[]string{s},
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return device.NewSlice(result.Results), nil
}
