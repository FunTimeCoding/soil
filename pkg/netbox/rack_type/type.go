package rack_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Type struct {
	Identifier int64
	Name       string
	Raw        *netbox.RackType
}
