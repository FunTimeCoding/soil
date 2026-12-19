package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DevicePowerPorts(
	x context.Context,
	device int64,
) ([]*power_port.Port, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.PowerPort, bool, error) {
			result, _, f := c.client.DcimAPI.DcimPowerPortsList(x).DeviceId(
				[]int64{device},
			).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return power_port.NewSlice(rows), nil
}
