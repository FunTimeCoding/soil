package convert

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func VirtualInterface(i *netbox.VMInterface) *server.VirtualInterface {
	return &server.VirtualInterface{
		Identifier: i.GetId(),
		Name:       i.GetName(),
	}
}
