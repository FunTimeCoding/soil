package inventory_item_role

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Role struct {
	Identifier int64
	Name       string
	Raw        *netbox.InventoryItemRole
}
