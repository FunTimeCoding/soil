package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
)

func (s *Service) RemoveDeviceLabel(
	x context.Context,
	device string,
	key string,
) error {
	d, e := s.netboxDevice(x, device)

	if e != nil {
		return e
	}

	return s.store.RemoveLabel(
		x,
		netboxConstant.DeviceAddress,
		d.Identifier,
		key,
	)
}
