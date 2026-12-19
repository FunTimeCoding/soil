package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) TagDevices(
	x context.Context,
	s string,
) ([]*device.Device, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Device, bool, error) {
			result, _, f := c.client.DcimAPI.DcimDevicesList(x).Limit(1000).Tag(
				[]string{s},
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
