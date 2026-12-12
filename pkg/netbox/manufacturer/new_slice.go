package manufacturer

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Manufacturer) []*Manufacturer {
	var result []*Manufacturer

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
