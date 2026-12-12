package inventory_item_role

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.InventoryItemRole) []*Role {
	var result []*Role

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
