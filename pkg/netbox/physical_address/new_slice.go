package physical_address

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.MACAddress) []*Address {
	var result []*Address

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
