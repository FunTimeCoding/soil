package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) DeviceRoles(x context.Context) ([]*device_role.Role, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*device_role.Role, error) {
			return s.client.DeviceRoles(y)
		},
	)
}
