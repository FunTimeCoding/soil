package console_server_port

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Port struct {
	Identifier int64
	Name       string
	Raw        *netbox.ConsoleServerPort
}
