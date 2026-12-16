package network

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"net"
)

type Interface struct {
	Identifier        int64
	Name              string
	Description       string
	PhysicalAddress   net.HardwareAddr
	Type              netbox.BulkInterfaceRequestType
	ManagementOnly    bool
	EthernetPowerMode string
	EthernetPowerType string
	Contexts          []netbox.BriefVirtualDeviceContext
	VirtualNetworks   []netbox.BriefVLAN
	WirelessNetworks  []netbox.BriefWirelessLAN
	Raw               *netbox.Interface
}
