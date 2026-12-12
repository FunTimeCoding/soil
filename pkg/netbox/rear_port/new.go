package rear_port

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.RearPort) *Port {
	return &Port{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
