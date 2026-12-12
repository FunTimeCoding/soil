package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/console_port"
	"github.com/funtimecoding/soil/pkg/netbox/console_server_port"
	"github.com/funtimecoding/soil/pkg/netbox/front_port"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/rear_port"
)

type CablingClient interface {
	Cables(x context.Context) ([]*cable.Cable, error)
	CreateCable(
		x context.Context,
		a *network.Interface,
		b *network.Interface,
	) (*cable.Cable, error)
	DeleteCable(
		x context.Context,
		identifier int64,
	) error
	ConsolePorts(x context.Context) ([]*console_port.Port, error)
	ConsoleServerPorts(x context.Context) ([]*console_server_port.Port, error)
	DeviceCables(
		x context.Context,
		device string,
	) ([]*cable.Cable, error)
	FrontPorts(x context.Context) ([]*front_port.Port, error)
	MustCables(x context.Context) []*cable.Cable
	MustConsolePorts(x context.Context) []*console_port.Port
	MustConsoleServerPorts(x context.Context) []*console_server_port.Port
	MustDeviceCables(
		x context.Context,
		device string,
	) []*cable.Cable
	MustFrontPorts(x context.Context) []*front_port.Port
	MustRearPorts(x context.Context) []*rear_port.Port
	RearPorts(x context.Context) ([]*rear_port.Port, error)
}
