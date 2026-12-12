package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateVirtualAddress(
	x context.Context,
	machine string,
	interfaceName string,
	address string,
	status string,
	domainName string,
) (*internet_address.Address, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*internet_address.Address, error) {
			m, e := s.client.VirtualMachine(y, machine)

			if e != nil {
				return nil, e
			}

			i, e := s.client.VirtualMachineInterface(y, m, interfaceName)

			if e != nil {
				return nil, e
			}

			return s.client.CreateVirtualAddress(
				y,
				i.GetId(),
				address,
				status,
				domainName,
			)
		},
	)
}
