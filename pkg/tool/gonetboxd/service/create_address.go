package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateAddress(
	x context.Context,
	device string,
	interfaceName string,
	address string,
	status string,
	domainName string,
) (*internet_address.Address, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*internet_address.Address, error) {
			d, e := s.client.Device(y, device)

			if e != nil {
				return nil, e
			}

			i, e := s.client.DeviceInterface(y, d, interfaceName)

			if e != nil {
				return nil, e
			}

			return s.client.CreateAddress(
				y,
				i.Identifier,
				address,
				status,
				domainName,
			)
		},
	)
}
