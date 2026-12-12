package inventory_item

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.InventoryItem) *Item {
	return &Item{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
