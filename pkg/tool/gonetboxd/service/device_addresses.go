package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) DeviceAddresses(
	x context.Context,
	device string,
) ([]*internet_address.Address, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*internet_address.Address, error) {
			return s.client.DeviceAddresses(y, device)
		},
	)
}
