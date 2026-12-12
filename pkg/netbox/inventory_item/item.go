package inventory_item

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Item struct {
	Identifier int64
	Name       string
	Raw        *netbox.InventoryItem
}
