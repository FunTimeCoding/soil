package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateWirelessNetwork(
	x context.Context,
	ssid string,
) (*wireless_network.Network, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*wireless_network.Network, error) {
			return s.client.CreateWirelessNetwork(y, ssid)
		},
	)
}
