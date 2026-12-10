package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateDeviceRole(
	x context.Context,
	name string,
	virtualMachine bool,
) (*device_role.Role, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*device_role.Role, error) {
			return s.client.CreateDeviceRole(y, name, virtualMachine)
		},
	)
}
