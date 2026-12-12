package user

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.User) *User {
	return &User{Identifier: v.GetId(), Name: v.GetDisplay(), Raw: v}
}
