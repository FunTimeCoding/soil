package power_panel

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.PowerPanel) *Panel {
	return &Panel{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
