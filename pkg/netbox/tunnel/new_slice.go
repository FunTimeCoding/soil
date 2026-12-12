package tunnel

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Tunnel) []*Tunnel {
	var result []*Tunnel

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
