package site

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Site) []*Site {
	var result []*Site

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
