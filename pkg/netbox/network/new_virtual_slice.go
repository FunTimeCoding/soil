package network

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewVirtualSlice(v []netbox.VMInterface) []*Interface {
	var result []*Interface

	for _, e := range v {
		result = append(result, NewVirtual(&e))
	}

	return result
}
