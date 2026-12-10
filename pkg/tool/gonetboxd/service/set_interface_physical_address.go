package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SetInterfacePhysicalAddress(
	x context.Context,
	device string,
	interfaceName string,
	address string,
) (*network.Interface, error) {
	h, e := physicalAddress(address)

	if e != nil {
		return nil, e
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*network.Interface, error) {
			d, f := s.client.Device(y, device)

			if f != nil {
				return nil, f
			}

			i, f := s.client.DeviceInterface(y, d, interfaceName)

			if f != nil {
				return nil, f
			}

			return s.client.UpdateInterface(y, d, interfaceName, i.Type, h)
		},
	)
}
