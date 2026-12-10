package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) DeviceInterfaces(
	x context.Context,
	device string,
) ([]*network.Interface, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*network.Interface, error) {
			d, e := s.client.Device(y, device)

			if e != nil {
				return nil, e
			}

			return s.client.DeviceInterfaces(y, d.Identifier)
		},
	)
}
