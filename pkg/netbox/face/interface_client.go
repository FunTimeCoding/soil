package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/interface_list"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"net"
)

type InterfaceClient interface {
	CreateInterface(
		x context.Context,
		d *device.Device,
		name string,
		t netbox.BulkInterfaceRequestType,
	) (*network.Interface, error)
	CreatePhysicalInterface(
		x context.Context,
		a net.HardwareAddr,
		description string,
		i *network.Interface,
	) (*physical_address.Address, error)
	SetInterfaceManagementOnly(
		x context.Context,
		d *device.Device,
		name string,
		only bool,
	) (*network.Interface, error)
	SetInterfaceEthernetPower(
		x context.Context,
		d *device.Device,
		name string,
		mode string,
		kind string,
	) (*network.Interface, error)
	UpdateInterface(
		x context.Context,
		d *device.Device,
		name string,
		t netbox.BulkInterfaceRequestType,
		h net.HardwareAddr,
	) (*network.Interface, error)
	PhysicalAddresses(x context.Context) ([]*physical_address.Address, error)
	DeviceInterface(
		x context.Context,
		d *device.Device,
		name string,
	) (*network.Interface, error)
	DeviceInterfaces(
		x context.Context,
		device int64,
	) (interface_list.List, error)
	AssignPhysicalToInterface(
		x context.Context,
		p *physical_address.Address,
		i *network.Interface,
	) (*physical_address.Address, error)
	CreateInterfacePhysical(
		x context.Context,
		d *device.Device,
		name string,
		t netbox.BulkInterfaceRequestType,
		h net.HardwareAddr,
	) (*network.Interface, error)
	CreatePhysical(
		x context.Context,
		a net.HardwareAddr,
		description string,
	) (*physical_address.Address, error)
	DeleteInterface(
		x context.Context,
		identifier int64,
	) error
	DeletePhysical(
		x context.Context,
		identifier int64,
	) error
	DeviceInterfaceExists(
		x context.Context,
		d *device.Device,
		name string,
	) (bool, error)
	EnsurePhysical(
		x context.Context,
		h net.HardwareAddr,
	) (*physical_address.Address, error)
	InterfaceAddresses(
		x context.Context,
		interfaceIdentifier int64,
	) (internet_address_list.List, error)
	MustCreateInterface(
		x context.Context,
		d *device.Device,
		name string,
		t netbox.BulkInterfaceRequestType,
	) *network.Interface
	MustCreatePhysical(
		x context.Context,
		a net.HardwareAddr,
		description string,
	) *physical_address.Address
	MustDeleteInterface(
		x context.Context,
		identifier int64,
	)
	MustDeviceInterface(
		x context.Context,
		d *device.Device,
		name string,
	) *network.Interface
	MustDeviceInterfaces(
		x context.Context,
		device int64,
	) interface_list.List
	MustInterfaceAddresses(
		x context.Context,
		interfaceIdentifier int64,
	) internet_address_list.List
	MustPhysicalAddress(
		x context.Context,
		a net.HardwareAddr,
	) *physical_address.Address
	MustPhysicalAddresses(x context.Context) []*physical_address.Address
	MustHardwarePhysicalAddresses(
		x context.Context,
		a net.HardwareAddr,
	) []*physical_address.Address
	MustUpdateInterface(
		x context.Context,
		d *device.Device,
		name string,
		t netbox.BulkInterfaceRequestType,
		h net.HardwareAddr,
	) *network.Interface
	MustUpdatePhysicalAddress(
		x context.Context,
		a *physical_address.Address,
		i *network.Interface,
	) *physical_address.Address
	PhysicalAddress(
		x context.Context,
		a net.HardwareAddr,
	) (*physical_address.Address, error)
	HardwarePhysicalAddresses(
		x context.Context,
		a net.HardwareAddr,
	) ([]*physical_address.Address, error)
	PhysicalExists(
		x context.Context,
		a net.HardwareAddr,
	) (bool, error)
	UpdatePhysicalAddress(
		x context.Context,
		a *physical_address.Address,
		i *network.Interface,
	) (*physical_address.Address, error)
}
