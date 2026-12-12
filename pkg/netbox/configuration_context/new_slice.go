package configuration_context

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.ConfigContext) []*Context {
	var result []*Context

	for i := range v {
		result = append(result, New(&v[i]))
	}

	return result
}
