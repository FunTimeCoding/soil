package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

type DeviceClient interface {
	CreateDevice(
		x context.Context,
		name string,
		o *device_role.Role,
		tags []string,
		y *device_type.Type,
		s *site.Site,
		n *tenant.Tenant,
	) (*device.Device, error)
	Device(
		x context.Context,
		n string,
	) (*device.Device, error)
	Devices(x context.Context) ([]*device.Device, error)
	DevicesByMatch(
		x context.Context,
		s string,
	) ([]*device.Device, error)
	RenameDevice(
		x context.Context,
		name string,
		newName string,
	) (*device.Device, error)
	SetDeviceDescription(
		x context.Context,
		name string,
		description string,
	) (*device.Device, error)
	SetDeviceLocation(
		x context.Context,
		name string,
		locationName string,
	) (*device.Device, error)
	SetDevicePlatform(
		x context.Context,
		name string,
		platformName string,
	) (*device.Device, error)
	SetDeviceRole(
		x context.Context,
		name string,
		roleName string,
	) (*device.Device, error)
	SetDeviceSite(
		x context.Context,
		name string,
		siteName string,
	) (*device.Device, error)
	SetDeviceType(
		x context.Context,
		name string,
		model string,
	) (*device.Device, error)
	SetDevicePrimaryAddress(
		x context.Context,
		name string,
		address string,
	) (*device.Device, error)
	SetDeviceOutOfBandAddress(
		x context.Context,
		name string,
		address string,
	) (*device.Device, error)
	SetDeviceSerial(
		x context.Context,
		name string,
		serial string,
	) (*device.Device, error)
	SetDeviceStatus(
		x context.Context,
		name string,
		status string,
	) (*device.Device, error)
	SetDeviceTenant(
		x context.Context,
		name string,
		tenantName string,
	) (*device.Device, error)
	DeleteDevice(
		x context.Context,
		identifier int64,
	) error
	DeviceExists(
		x context.Context,
		name string,
	) (bool, error)
	DevicesByName(
		x context.Context,
		s string,
	) ([]*device.Device, error)
	MustCreateDevice(
		x context.Context,
		name string,
		o *device_role.Role,
		tags []string,
		y *device_type.Type,
		s *site.Site,
		n *tenant.Tenant,
	) *device.Device
	MustDevice(
		x context.Context,
		n string,
	) *device.Device
	MustDevices(x context.Context) []*device.Device
	MustDevicesByMatch(
		x context.Context,
		s string,
	) []*device.Device
	MustDevicesByName(
		x context.Context,
		s string,
	) []*device.Device
	UnsetSerial(
		x context.Context,
		device string,
	) (*device.Device, error)
	UpdateSerial(
		x context.Context,
		device string,
		serial string,
	) (*device.Device, error)
}
