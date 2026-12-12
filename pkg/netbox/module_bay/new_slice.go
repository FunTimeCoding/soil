package module_bay

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.ModuleBay) []*Bay {
	var result []*Bay

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
