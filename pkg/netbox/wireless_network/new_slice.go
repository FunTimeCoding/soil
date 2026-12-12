package wireless_network

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.WirelessLAN) []*Network {
	var result []*Network

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
