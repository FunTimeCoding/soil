package platform

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Platform struct {
	Identifier int64
	Name       string
	Slug       string
	Raw        *netbox.Platform
}
