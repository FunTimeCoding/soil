package location

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.Location) *Location {
	return &Location{
		Identifier: v.GetId(),
		Name:       v.GetDisplay(),
		Slug:       v.GetSlug(),
		Raw:        v,
	}
}
