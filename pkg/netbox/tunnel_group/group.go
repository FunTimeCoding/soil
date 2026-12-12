package tunnel_group

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Group struct {
	Identifier int64
	Name       string
	Slug       string
	Raw        *netbox.TunnelGroup
}
