package contact_group

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.ContactGroup) []*Group {
	var result []*Group

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
