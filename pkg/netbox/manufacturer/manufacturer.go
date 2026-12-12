package manufacturer

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Manufacturer struct {
	Identifier int64
	Name       string
	Slug       string
	Raw        *netbox.Manufacturer
}
