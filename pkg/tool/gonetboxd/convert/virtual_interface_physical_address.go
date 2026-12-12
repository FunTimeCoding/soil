package convert

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func VirtualInterfacePhysicalAddress(
	v *netbox.VMInterface,
	address string,
) *server.PhysicalAddress {
	name := v.GetName()

	return &server.PhysicalAddress{
		Identifier: v.GetId(),
		Address:    address,
		Interface:  &name,
	}
}
