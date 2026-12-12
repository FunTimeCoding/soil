package netbox_tester

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func VirtualInterface() *network.Interface {
	return network.New(
		&netbox.Interface{
			Name: constant.Eth0,
			Type: netbox.InterfaceType{
				Value: new(
					netbox.BulkInterfaceRequestType(constant.InterfaceVirtual),
				),
			},
		},
	)
}
