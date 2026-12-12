package console_server_port

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.ConsoleServerPort) *Port {
	return &Port{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
