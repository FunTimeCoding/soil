package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) InventoryItems(x context.Context) ([]*inventory_item.Item, error) {
	result, _, e := c.client.DcimAPI.DcimInventoryItemsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return inventory_item.NewSlice(result.Results), nil
}
