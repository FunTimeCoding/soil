package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) RemoveTag(
	x context.Context,
	deviceName string,
	tag string,
) (*device.Device, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*device.Device, error) {
			return s.client.RemoveTag(y, deviceName, tag)
		},
	)
}
