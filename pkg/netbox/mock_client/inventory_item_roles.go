package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item_role"
)

func (c *Client) InventoryItemRoles(context.Context) ([]*inventory_item_role.Role, error) {
	return nil, c.Failure
}
