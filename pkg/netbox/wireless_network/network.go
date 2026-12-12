package wireless_network

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Network struct {
	Identifier int64
	Name       string
	Raw        *netbox.WirelessLAN
}
