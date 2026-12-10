package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UpdateDeviceRole(
	x context.Context,
	name string,
	newName *string,
) (*device_role.Role, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*device_role.Role, error) {
			if newName == nil {
				return s.client.DeviceRole(y, name)
			}

			return s.client.RenameDeviceRole(y, name, *newName)
		},
	)
}
