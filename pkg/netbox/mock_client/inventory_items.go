package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item"
)

func (c *Client) InventoryItems(context.Context) ([]*inventory_item.Item, error) {
	return nil, c.Failure
}
