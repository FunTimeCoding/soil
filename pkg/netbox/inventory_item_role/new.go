package inventory_item_role

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.InventoryItemRole) *Role {
	return &Role{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
