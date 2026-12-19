package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item_role"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) InventoryItemRoles(x context.Context) ([]*inventory_item_role.Role, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.InventoryItemRole, bool, error) {
			result, _, f := c.client.DcimAPI.DcimInventoryItemRolesList(x).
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

	return inventory_item_role.NewSlice(rows), nil
}
