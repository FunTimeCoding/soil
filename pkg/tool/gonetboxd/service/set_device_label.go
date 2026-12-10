package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Service) SetDeviceLabel(
	x context.Context,
	device string,
	key string,
	value string,
) (*label.Label, error) {
	d, e := s.deviceByName(x, device)

	if e != nil {
		return nil, e
	}

	return s.store.SetLabel(
		netboxConstant.DeviceAddress,
		d.Identifier,
		key,
		value,
	)
}
