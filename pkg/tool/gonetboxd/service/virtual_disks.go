package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_disk"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) VirtualDisks(
	x context.Context,
	machine string,
) ([]*virtual_disk.Disk, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*virtual_disk.Disk, error) {
			m, e := s.client.VirtualMachine(y, machine)

			if e != nil {
				return nil, e
			}

			return s.client.VirtualMachineDisks(y, m)
		},
	)
}
