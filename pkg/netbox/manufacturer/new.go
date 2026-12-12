package manufacturer

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.Manufacturer) *Manufacturer {
	return &Manufacturer{
		Identifier: v.GetId(),
		Name:       v.GetName(),
		Slug:       v.GetSlug(),
		Raw:        v,
	}
}
