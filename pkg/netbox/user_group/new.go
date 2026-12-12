package user_group

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.Group) *Group {
	return &Group{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
