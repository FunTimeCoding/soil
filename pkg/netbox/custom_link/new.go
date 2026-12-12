package custom_link

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.CustomLink) *Link {
	return &Link{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
