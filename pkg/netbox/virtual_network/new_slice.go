package virtual_network

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.VLAN) []*Network {
	var result []*Network

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
