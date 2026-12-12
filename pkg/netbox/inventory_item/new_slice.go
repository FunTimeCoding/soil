package inventory_item

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.InventoryItem) []*Item {
	var result []*Item

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
