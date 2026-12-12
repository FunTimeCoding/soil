package virtual_chassis

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Chassis struct {
	Identifier int64
	Name       string
	Raw        *netbox.VirtualChassis
}
