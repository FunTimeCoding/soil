package power_port

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.PowerPort) *Port {
	return &Port{
		Identifier: v.GetId(),
		Name:       v.GetName(),
		Device:     v.Device.GetName(),
		Raw:        v,
	}
}
