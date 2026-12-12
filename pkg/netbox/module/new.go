package module

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.Module) *Module {
	return &Module{
		Identifier:  v.GetId(),
		Name:        v.GetDisplay(),
		Description: v.GetDescription(),
		Raw:         v,
	}
}
