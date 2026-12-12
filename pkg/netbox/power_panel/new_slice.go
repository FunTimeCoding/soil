package power_panel

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.PowerPanel) []*Panel {
	var result []*Panel

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
