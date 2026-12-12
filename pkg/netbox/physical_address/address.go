package physical_address

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/types/virtual_interface"
	"net"
)

type Address struct {
	Identifier       int64
	Name             string
	Address          net.HardwareAddr
	ObjectType       string
	ObjectIdentifier int64
	Interface        *netbox.BriefInterface
	VirtualInterface *virtual_interface.Interface
	Raw              *netbox.MACAddress
}
