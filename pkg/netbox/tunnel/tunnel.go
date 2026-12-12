package tunnel

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Tunnel struct {
	Identifier int64
	Name       string
	Raw        *netbox.Tunnel
}
