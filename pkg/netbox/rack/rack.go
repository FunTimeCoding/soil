package rack

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Rack struct {
	Identifier int64
	Name       string
	Link       string
	Raw        *netbox.Rack
}
