package virtual_device_context

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.VirtualDeviceContext) []*Context {
	var result []*Context

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
