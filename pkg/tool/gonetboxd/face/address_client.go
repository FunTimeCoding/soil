package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

type AddressClient interface {
	CreateAddress(
		x context.Context,
		device string,
		interfaceName string,
		address string,
		status string,
		domainName string,
	) (client.Address, error)
	CreateService(
		x context.Context,
		body client.CreateServiceRequest,
	) (client.Service, error)
	DeleteService(
		x context.Context,
		identifier int64,
	) error
	ListServices(
		x context.Context,
		device string,
		machine string,
	) ([]*client.Service, error)
	UpdateAddress(
		x context.Context,
		identifier int64,
		body client.UpdateAddressRequest,
	) (client.Address, error)
	UpdateService(
		x context.Context,
		identifier int64,
		body client.UpdateServiceRequest,
	) (client.Service, error)
	CreateAddressRange(
		x context.Context,
		start string,
		end string,
		status string,
		description string,
	) (client.AddressRange, error)
	CreatePrefix(
		x context.Context,
		prefix string,
		site string,
		description string,
	) (client.Prefix, error)
	DeleteAddress(
		x context.Context,
		identifier int64,
	) error
	ListAddressRanges(
		x context.Context,
	) ([]*client.AddressRange, error)
	ListAddresses(
		x context.Context,
		name string,
	) ([]*client.Address, error)
	ListPhysicalAddresses(
		x context.Context,
	) ([]client.PhysicalAddressOwner, error)
	ListPrefixAddresses(
		x context.Context,
		prefix string,
	) ([]*client.Address, error)
	ListPrefixes(
		x context.Context,
	) ([]*client.Prefix, error)
	SetInterfacePhysicalAddress(
		x context.Context,
		device string,
		name string,
		address string,
	) (client.PhysicalAddress, error)
	SetInterfaceEthernetPower(
		x context.Context,
		device string,
		name string,
		mode string,
		kind string,
	) (client.Interface, error)
}
