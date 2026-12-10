package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item_role"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) InventoryItemRoles(x context.Context) ([]*inventory_item_role.Role, error) {
	result, _, e := c.client.DcimAPI.DcimInventoryItemRolesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return inventory_item_role.NewSlice(result.Results), nil
}
