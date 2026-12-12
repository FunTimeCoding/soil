package wireless_link

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.WirelessLink) *Link {
	return &Link{Identifier: v.GetId(), Name: v.GetDisplay(), Raw: v}
}
