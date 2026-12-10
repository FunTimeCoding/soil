package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
)

type PowerClient interface {
	CreatePowerCable(
		x context.Context,
		o *power_outlet.Outlet,
		p *power_port.Port,
	) (*cable.Cable, error)
	CreatePowerOutlet(
		x context.Context,
		d *device.Device,
		name string,
	) (*power_outlet.Outlet, error)
	CreatePowerPort(
		x context.Context,
		d *device.Device,
		name string,
	) (*power_port.Port, error)
	DevicePowerOutlet(
		x context.Context,
		d *device.Device,
		name string,
	) (*power_outlet.Outlet, error)
	DevicePowerOutlets(
		x context.Context,
		device int32,
	) ([]*power_outlet.Outlet, error)
	DevicePowerPort(
		x context.Context,
		d *device.Device,
		name string,
	) (*power_port.Port, error)
	DevicePowerPorts(
		x context.Context,
		device int32,
	) ([]*power_port.Port, error)
}
