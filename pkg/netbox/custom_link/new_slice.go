package custom_link

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.CustomLink) []*Link {
	var result []*Link

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
