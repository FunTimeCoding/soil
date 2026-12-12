package network

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Interface) []*Interface {
	var result []*Interface

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
