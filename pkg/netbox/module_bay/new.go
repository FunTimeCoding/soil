package module_bay

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(b *netbox.ModuleBay) *Bay {
	return &Bay{
		Identifier:  b.GetId(),
		Name:        b.GetName(),
		Description: b.GetDescription(),
		Raw:         b,
	}
}
