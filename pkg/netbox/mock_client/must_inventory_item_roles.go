package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item_role"
)

func (c *Client) MustInventoryItemRoles(x context.Context) []*inventory_item_role.Role {
	result, e := c.InventoryItemRoles(x)
	errors.PanicOnError(e)

	return result
}
