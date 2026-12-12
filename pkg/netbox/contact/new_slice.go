package contact

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Contact) []*Contact {
	var result []*Contact

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
