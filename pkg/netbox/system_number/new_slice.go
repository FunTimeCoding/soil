package system_number

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.ASN) []*Number {
	var result []*Number

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
