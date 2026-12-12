package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DevicePowerPorts(
	x context.Context,
	device int64,
) ([]*power_port.Port, error) {
	result, _, e := c.client.DcimAPI.DcimPowerPortsList(x).DeviceId(
		[]int64{device},
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return power_port.NewSlice(result.Results), nil
}
