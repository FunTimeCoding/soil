package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network_group"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_link"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network_group"
)

type NetworkClient interface {
	CreateTunnel(
		x context.Context,
		name string,
		encapsulation string,
		group *tunnel_group.Group,
	) (*tunnel.Tunnel, error)
	CreateTunnelGroup(
		x context.Context,
		name string,
	) (*tunnel_group.Group, error)
	CreateTunnelTermination(
		x context.Context,
		t *tunnel.Tunnel,
		terminationType string,
		terminationIdentifier int64,
		role string,
	) (*tunnel_termination.Termination, error)
	CreateWirelessNetwork(
		x context.Context,
		ssid string,
	) (*wireless_network.Network, error)
	Tunnel(
		x context.Context,
		n string,
	) (*tunnel.Tunnel, error)
	TunnelGroup(
		x context.Context,
		n string,
	) (*tunnel_group.Group, error)
	TunnelGroups(x context.Context) ([]*tunnel_group.Group, error)
	Tunnels(x context.Context) ([]*tunnel.Tunnel, error)
	TunnelTerminations(x context.Context) ([]*tunnel_termination.Termination, error)
	WirelessNetworks(x context.Context) ([]*wireless_network.Network, error)
	MustTunnelGroups(x context.Context) []*tunnel_group.Group
	MustTunnels(x context.Context) []*tunnel.Tunnel
	MustVirtualNetworkGroups(x context.Context) []*virtual_network_group.Group
	MustVirtualNetworks(x context.Context) []*virtual_network.Network
	MustWirelessLinks(x context.Context) []*wireless_link.Link
	MustWirelessNetworkGroups(x context.Context) []*wireless_network_group.Group
	MustWirelessNetworks(x context.Context) []*wireless_network.Network
	VirtualNetworkGroups(x context.Context) ([]*virtual_network_group.Group, error)
	VirtualNetworks(x context.Context) ([]*virtual_network.Network, error)
	WirelessLinks(x context.Context) ([]*wireless_link.Link, error)
	WirelessNetworkGroups(x context.Context) ([]*wireless_network_group.Group, error)
}
