package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_chassis"
)

func (c *Client) VirtualChassis(x context.Context) ([]*virtual_chassis.Chassis, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.VirtualChassis, bool, error) {
			result, _, f := c.client.DcimAPI.DcimVirtualChassisList(x).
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

	return virtual_chassis.NewSlice(rows), nil
}
