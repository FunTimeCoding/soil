package wireless_network_group

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Group struct {
	Identifier int64
	Name       string
	Raw        *netbox.WirelessLANGroup
}
