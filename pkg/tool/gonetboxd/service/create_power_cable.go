package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreatePowerCable(
	x context.Context,
	outletDevice string,
	outlet string,
	portDevice string,
	port string,
) (*cable.Cable, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*cable.Cable, error) {
			a, e := s.client.Device(y, outletDevice)

			if e != nil {
				return nil, e
			}

			o, e := s.client.DevicePowerOutlet(y, a, outlet)

			if e != nil {
				return nil, e
			}

			b, e := s.client.Device(y, portDevice)

			if e != nil {
				return nil, e
			}

			p, e := s.client.DevicePowerPort(y, b, port)

			if e != nil {
				return nil, e
			}

			return s.client.CreatePowerCable(y, o, p)
		},
	)
}
