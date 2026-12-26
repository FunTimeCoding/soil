package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Service) Device(
	x context.Context,
	name string,
) (*device.Device, []*label.Label, error) {
	d, e := s.netboxDevice(x, name)

	if e != nil {
		return nil, nil, e
	}

	labels, e := s.store.Labels(x, netboxConstant.DeviceAddress, d.Identifier)

	if e != nil {
		return nil, nil, e
	}

	return d, labels, nil
}
