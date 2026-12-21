package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item"
)

func (c *Client) MustInventoryItems(x context.Context) []*inventory_item.Item {
	result, e := c.InventoryItems(x)
	errors.Panic(e)

	return result
}
