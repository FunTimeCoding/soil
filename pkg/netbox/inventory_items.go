package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) InventoryItems(x context.Context) ([]*inventory_item.Item, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.InventoryItem, bool, error) {
			result, _, f := c.client.DcimAPI.DcimInventoryItemsList(x).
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

	return inventory_item.NewSlice(rows), nil
}
