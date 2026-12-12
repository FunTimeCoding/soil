package module_type_profile

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.ModuleTypeProfile) []*Profile {
	var result []*Profile

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
