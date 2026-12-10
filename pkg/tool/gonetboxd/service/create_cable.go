package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateCable(
	x context.Context,
	deviceA string,
	interfaceA string,
	deviceB string,
	interfaceB string,
) (*cable.Cable, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*cable.Cable, error) {
			a, e := s.client.Device(y, deviceA)

			if e != nil {
				return nil, e
			}

			sideA, e := s.client.DeviceInterface(y, a, interfaceA)

			if e != nil {
				return nil, e
			}

			b, e := s.client.Device(y, deviceB)

			if e != nil {
				return nil, e
			}

			sideB, e := s.client.DeviceInterface(y, b, interfaceB)

			if e != nil {
				return nil, e
			}

			return s.client.CreateCable(y, sideA, sideB)
		},
	)
}
