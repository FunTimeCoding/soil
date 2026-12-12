package virtual_chassis

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.VirtualChassis) *Chassis {
	return &Chassis{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
