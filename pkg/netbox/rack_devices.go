package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) RackDevices(
	x context.Context,
	i int64,
) ([]*device.Device, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Device, bool, error) {
			result, _, f := c.client.DcimAPI.DcimDevicesList(x).RackId(
				[]int64{i},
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

	return device.NewSlice(rows), nil
}
