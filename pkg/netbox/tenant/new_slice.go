package tenant

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Tenant) []*Tenant {
	var result []*Tenant

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
