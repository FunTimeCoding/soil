package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) WirelessNetworks(x context.Context) ([]*wireless_network.Network, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*wireless_network.Network, error) {
			return s.client.WirelessNetworks(y)
		},
	)
}
