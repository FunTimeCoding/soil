package power_panel

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Panel struct {
	Identifier int64
	Name       string
	Raw        *netbox.PowerPanel
}
