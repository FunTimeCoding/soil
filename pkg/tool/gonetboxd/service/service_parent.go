package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
)

func (s *Service) serviceParent(
	x context.Context,
	device string,
	machine string,
) (string, string, int64, error) {
	if (device == "") == (machine == "") {
		return "", "", 0, validation.New(constant.ParentNotOne)
	}

	if device != "" {
		d, e := s.client.Device(x, device)

		if e != nil {
			return "", "", 0, e
		}

		return netboxConstant.DeviceObject, device, d.Identifier, nil
	}

	m, e := s.client.VirtualMachine(x, machine)

	if e != nil {
		return "", "", 0, e
	}

	return netboxConstant.VirtualMachineObject, machine, m.Identifier, nil
}
