package platform

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.Platform) *Platform {
	return &Platform{
		Identifier: v.GetId(),
		Name:       v.GetName(),
		Slug:       v.GetSlug(),
		Raw:        v,
	}
}
