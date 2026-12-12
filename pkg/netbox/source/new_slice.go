package source

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.DataSource) []*Source {
	var result []*Source

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
