package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/power_feed"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/netbox/power_panel"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
	"github.com/funtimecoding/soil/pkg/netbox/rack_role"
	"github.com/funtimecoding/soil/pkg/netbox/rack_type"
)

type RackClient interface {
	RackDevices(
		x context.Context,
		i int32,
	) ([]*device.Device, error)
	MustRackDevices(
		x context.Context,
		i int32,
	) []*device.Device
	MustPowerFeeds(x context.Context) []*power_feed.Feed
	MustPowerOutlets(x context.Context) []*power_outlet.Outlet
	MustPowerPanels(x context.Context) []*power_panel.Panel
	MustPowerPorts(x context.Context) []*power_port.Port
	MustRack(
		x context.Context,
		n string,
	) *rack.Rack
	MustRackRoles(x context.Context) []*rack_role.Role
	MustRackTypes(x context.Context) []*rack_type.Type
	MustRacks(x context.Context) []*rack.Rack
	PowerFeeds(x context.Context) ([]*power_feed.Feed, error)
	PowerOutlets(x context.Context) ([]*power_outlet.Outlet, error)
	PowerPanels(x context.Context) ([]*power_panel.Panel, error)
	PowerPorts(x context.Context) ([]*power_port.Port, error)
	Rack(
		x context.Context,
		n string,
	) (*rack.Rack, error)
	RackRoles(x context.Context) ([]*rack_role.Role, error)
	RackTypes(x context.Context) ([]*rack_type.Type, error)
	Racks(x context.Context) ([]*rack.Rack, error)
	RacksByName(
		x context.Context,
		n string,
	) ([]*rack.Rack, error)
}
