package wireless_link

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Link struct {
	Identifier int64
	Name       string
	Raw        *netbox.WirelessLink
}
