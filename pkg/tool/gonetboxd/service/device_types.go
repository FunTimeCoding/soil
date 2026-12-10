package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) DeviceTypes(x context.Context) ([]*device_type.Type, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*device_type.Type, error) {
			return s.client.DeviceTypes(y)
		},
	)
}
