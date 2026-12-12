package user

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.User) []*User {
	var result []*User

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
