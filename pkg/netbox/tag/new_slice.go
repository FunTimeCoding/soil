package tag

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Tag) []*Tag {
	var result []*Tag

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
