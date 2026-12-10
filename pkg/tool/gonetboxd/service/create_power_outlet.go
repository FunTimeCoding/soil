package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreatePowerOutlet(
	x context.Context,
	device string,
	name string,
) (*power_outlet.Outlet, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*power_outlet.Outlet, error) {
			d, e := s.client.Device(y, device)

			if e != nil {
				return nil, e
			}

			return s.client.CreatePowerOutlet(y, d, name)
		},
	)
}
