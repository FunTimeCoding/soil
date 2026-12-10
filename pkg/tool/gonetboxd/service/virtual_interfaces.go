package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) VirtualInterfaces(
	x context.Context,
	machine string,
) ([]*network.Interface, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*network.Interface, error) {
			m, e := s.client.VirtualMachine(y, machine)

			if e != nil {
				return nil, e
			}

			return s.client.VirtualMachineInterfaces(y, m)
		},
	)
}
