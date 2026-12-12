package power_port

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Port struct {
	Identifier int64
	Name       string
	Device     string
	Raw        *netbox.PowerPort
}
