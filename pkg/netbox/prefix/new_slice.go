package prefix

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Prefix) []*Prefix {
	var result []*Prefix

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
