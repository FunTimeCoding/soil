package rack_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.RackType) *Type {
	return &Type{Identifier: v.GetId(), Name: v.GetModel(), Raw: v}
}
