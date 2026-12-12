package module_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.ModuleType) *Type {
	return &Type{Identifier: v.GetId(), Model: v.GetModel(), Raw: v}
}
