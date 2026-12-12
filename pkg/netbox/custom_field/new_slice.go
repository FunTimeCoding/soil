package custom_field

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.CustomField) []*Field {
	var result []*Field

	for i := range v {
		result = append(result, New(&v[i]))
	}

	return result
}
