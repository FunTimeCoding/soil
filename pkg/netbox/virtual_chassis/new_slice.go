package virtual_chassis

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.VirtualChassis) []*Chassis {
	var result []*Chassis

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
