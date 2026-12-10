package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/netbox-community/go-netbox/v4"
)

func (s *Service) CreateVirtualInterface(
	x context.Context,
	machine string,
	name string,
) (*netbox.VMInterface, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*netbox.VMInterface, error) {
			m, e := s.client.VirtualMachine(y, machine)

			if e != nil {
				return nil, e
			}

			return s.client.CreateVirtualInterface(y, m, name)
		},
	)
}
