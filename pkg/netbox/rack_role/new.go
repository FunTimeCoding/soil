package rack_role

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.RackRole) *Role {
	return &Role{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
