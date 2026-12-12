package user

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type User struct {
	Identifier int64
	Name       string
	Raw        *netbox.User
}
