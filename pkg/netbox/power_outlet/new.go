package power_outlet

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.PowerOutlet) *Outlet {
	result := &Outlet{
		Identifier: v.GetId(),
		Name:       v.GetName(),
		Device:     v.Device.GetName(),
		Raw:        v,
	}
	result.ConnectedDevice, result.ConnectedPort = peer(v.LinkPeers)

	return result
}
