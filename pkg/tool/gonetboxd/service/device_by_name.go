package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) deviceByName(
	x context.Context,
	name string,
) (*device.Device, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*device.Device, error) {
			return s.client.Device(y, name)
		},
	)
}
