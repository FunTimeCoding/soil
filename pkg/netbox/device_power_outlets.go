package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DevicePowerOutlets(
	x context.Context,
	device int64,
) ([]*power_outlet.Outlet, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.PowerOutlet, bool, error) {
			result, _, f := c.client.DcimAPI.DcimPowerOutletsList(x).DeviceId(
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

	return power_outlet.NewSlice(rows), nil
}
