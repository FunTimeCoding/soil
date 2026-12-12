package location

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Location) []*Location {
	var result []*Location

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
