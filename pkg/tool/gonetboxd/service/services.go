package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
)

func (s *Service) Services(
	x context.Context,
	device string,
	machine string,
) ([]*service.Service, error) {
	if device != "" && machine != "" {
		return nil, validation.New(constant.ParentNotOne)
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) ([]*service.Service, error) {
			if device != "" {
				return s.client.DeviceServices(y, device)
			}

			if machine != "" {
				return s.client.VirtualMachineServices(y, machine)
			}

			return s.client.Services(y)
		},
	)
}
