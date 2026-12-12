package module_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.ModuleType) []*Type {
	var result []*Type

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
