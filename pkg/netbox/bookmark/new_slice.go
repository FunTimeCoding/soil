package bookmark

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Bookmark) []*Bookmark {
	var result []*Bookmark

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
