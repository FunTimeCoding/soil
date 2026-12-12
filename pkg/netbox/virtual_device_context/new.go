package virtual_device_context

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.VirtualDeviceContext) *Context {
	return &Context{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
