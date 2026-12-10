package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateDeviceType(
	x context.Context,
	model string,
	manufacturer string,
) (*device_type.Type, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*device_type.Type, error) {
			m, e := s.client.Manufacturer(y, manufacturer)

			if e != nil {
				return nil, e
			}

			return s.client.CreateDeviceType(y, model, m)
		},
	)
}
