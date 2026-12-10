package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SetDeviceCustomFields(
	x context.Context,
	name string,
	fields map[string]any,
) (*device.Device, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*device.Device, error) {
			return s.client.SetDeviceCustomFields(y, name, fields)
		},
	)
}
