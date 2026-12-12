package virtual_network

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.VLAN) *Network {
	return &Network{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
