package console_port

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.ConsolePort) *Port {
	return &Port{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
