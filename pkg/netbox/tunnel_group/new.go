package tunnel_group

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.TunnelGroup) *Group {
	return &Group{
		Identifier: v.GetId(),
		Name:       v.GetName(),
		Slug:       v.GetSlug(),
		Raw:        v,
	}
}
