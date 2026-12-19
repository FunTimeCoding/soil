package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/rack_role"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) RackRoles(x context.Context) ([]*rack_role.Role, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.RackRole, bool, error) {
			result, _, f := c.client.DcimAPI.DcimRackRolesList(x).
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

	return rack_role.NewSlice(rows), nil
}
