package tunnel

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.Tunnel) *Tunnel {
	return &Tunnel{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
