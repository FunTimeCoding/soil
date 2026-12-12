package power_outlet

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.PowerOutlet) []*Outlet {
	var result []*Outlet

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
