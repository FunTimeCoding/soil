package platform

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Platform) []*Platform {
	var result []*Platform

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
