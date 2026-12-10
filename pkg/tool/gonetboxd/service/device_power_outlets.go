package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) DevicePowerOutlets(
	x context.Context,
	device string,
) ([]*power_outlet.Outlet, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*power_outlet.Outlet, error) {
			d, e := s.client.Device(y, device)

			if e != nil {
				return nil, e
			}

			return s.client.DevicePowerOutlets(y, d.Identifier)
		},
	)
}
