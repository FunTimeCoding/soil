package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceRoles(x context.Context) ([]*device_role.Role, error) {
	if len(c.cache.DeviceRoles) != 0 {
		return c.cache.DeviceRoles, nil
	}

	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.DeviceRole, bool, error) {
			result, _, f := c.client.DcimAPI.DcimDeviceRolesList(x).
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

	c.cache.DeviceRoles = device_role.NewSlice(rows)

	return c.cache.DeviceRoles, nil
}
