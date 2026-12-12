package wireless_network

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.WirelessLAN) *Network {
	return &Network{Identifier: v.GetId(), Name: v.GetDisplay(), Raw: v}
}
