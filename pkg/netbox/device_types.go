package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceTypes(x context.Context) ([]*device_type.Type, error) {
	if len(c.cache.DeviceTypes) != 0 {
		return c.cache.DeviceTypes, nil
	}

	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.DeviceType, bool, error) {
			result, _, f := c.client.DcimAPI.DcimDeviceTypesList(x).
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

	c.cache.DeviceTypes = device_type.NewSlice(rows)

	return c.cache.DeviceTypes, nil
}
