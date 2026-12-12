package internet_address

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"net"
)

type Address struct {
	Identifier       int64
	Name             string
	Address          net.IP
	Network          *net.IPNet
	ObjectType       string
	ObjectIdentifier int64
	Interface        string
	Device           string
	VirtualMachine   string
	Role             string
	Status           string
	DomainName       string
	Description      string
	Raw              *netbox.IPAddress
}
