package device

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Device) []*Device {
	var result []*Device

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
