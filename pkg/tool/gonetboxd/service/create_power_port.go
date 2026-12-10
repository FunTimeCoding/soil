package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreatePowerPort(
	x context.Context,
	device string,
	name string,
) (*power_port.Port, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*power_port.Port, error) {
			d, e := s.client.Device(y, device)

			if e != nil {
				return nil, e
			}

			return s.client.CreatePowerPort(y, d, name)
		},
	)
}
