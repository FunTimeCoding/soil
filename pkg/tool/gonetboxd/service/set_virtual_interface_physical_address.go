package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SetVirtualInterfacePhysicalAddress(
	x context.Context,
	machine string,
	interfaceName string,
	address string,
) (*netbox.VMInterface, error) {
	h, e := physicalAddress(address)

	if e != nil {
		return nil, e
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*netbox.VMInterface, error) {
			m, f := s.client.VirtualMachine(y, machine)

			if f != nil {
				return nil, f
			}

			return s.client.UpdateVirtualInterface(y, m, interfaceName, h)
		},
	)
}
