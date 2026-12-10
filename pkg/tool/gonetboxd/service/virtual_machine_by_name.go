package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) virtualMachineByName(
	x context.Context,
	name string,
) (*virtual_machine.Machine, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*virtual_machine.Machine, error) {
			return s.client.VirtualMachine(y, name)
		},
	)
}
