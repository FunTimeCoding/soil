package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/address_change"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_range"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/netbox/service_change"
	"github.com/funtimecoding/soil/pkg/netbox/service_request"
	"github.com/funtimecoding/soil/pkg/netbox/service_template"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"net"
)

type AddressClient interface {
	CreateAddress(
		x context.Context,
		interfaceIdentifier int64,
		address string,
		status string,
		domainName string,
	) (*internet_address.Address, error)
	CreateService(
		x context.Context,
		r *service_request.Request,
	) (*service.Service, error)
	DeleteService(
		x context.Context,
		identifier int64,
	) error
	DeviceServices(
		x context.Context,
		device string,
	) ([]*service.Service, error)
	ServiceByIdentifier(
		x context.Context,
		identifier int64,
	) (*service.Service, error)
	UpdateAddress(
		x context.Context,
		identifier int64,
		d *address_change.Change,
	) (*internet_address.Address, error)
	UpdateService(
		x context.Context,
		identifier int64,
		d *service_change.Change,
	) (*service.Service, error)
	VirtualMachineServices(
		x context.Context,
		machine string,
	) ([]*service.Service, error)
	CreateInternetAddressRange(
		x context.Context,
		start string,
		end string,
		status string,
		description string,
	) (*internet_address_range.Range, error)
	CreatePrefix(
		x context.Context,
		cidr string,
		s *site.Site,
		description string,
	) (*prefix.Prefix, error)
	DeleteInternet(
		x context.Context,
		identifier int64,
	) error
	DeviceAddresses(
		x context.Context,
		device string,
	) ([]*internet_address.Address, error)
	InternetAddressRanges(x context.Context) ([]*internet_address_range.Range, error)
	Prefixes(x context.Context) ([]*prefix.Prefix, error)
	CreateInternet(
		x context.Context,
		objectType string,
		objectIdentifier int64,
		i net.IP,
		m net.IPMask,
	) (*netbox.IPAddress, error)
	FindUnusedAddress(
		x context.Context,
		sub *net.IPNet,
	) (net.IP, error)
	InternetAddresses(x context.Context) ([]*internet_address.Address, error)
	MustCreateInternet(
		x context.Context,
		objectType string,
		objectIdentifier int64,
		i net.IP,
		m net.IPMask,
	) *netbox.IPAddress
	MustDeviceAddresses(
		x context.Context,
		device string,
	) []*internet_address.Address
	MustFindUnusedAddress(
		x context.Context,
		sub *net.IPNet,
	) net.IP
	MustInternetAddressRanges(x context.Context) []*internet_address_range.Range
	MustInternetAddresses(x context.Context) []*internet_address.Address
	MustPrefixByDescription(
		x context.Context,
		d string,
	) *prefix.Prefix
	MustPrefixByName(
		x context.Context,
		n string,
	) *prefix.Prefix
	MustPrefixes(x context.Context) []*prefix.Prefix
	MustServiceTemplates(x context.Context) []*service_template.Template
	MustServices(x context.Context) []*service.Service
	PrefixAddresses(
		x context.Context,
		prefix string,
	) ([]*internet_address.Address, error)
	PrefixByDescription(
		x context.Context,
		d string,
	) (*prefix.Prefix, error)
	PrefixByName(
		x context.Context,
		n string,
	) (*prefix.Prefix, error)
	ServiceTemplates(x context.Context) ([]*service_template.Template, error)
	Services(x context.Context) ([]*service.Service, error)
}
