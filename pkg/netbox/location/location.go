package location

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Location struct {
	Identifier int64
	Name       string
	Slug       string
	Raw        *netbox.Location
}
