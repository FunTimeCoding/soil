package power_outlet

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Outlet struct {
	Identifier      int64
	Name            string
	Device          string
	ConnectedDevice string
	ConnectedPort   string
	Raw             *netbox.PowerOutlet
}
