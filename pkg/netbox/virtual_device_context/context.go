package virtual_device_context

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Context struct {
	Identifier int64
	Name       string
	Raw        *netbox.VirtualDeviceContext
}
