package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) VirtualMachineAddresses(
	x context.Context,
	machine string,
) ([]*internet_address.Address, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*internet_address.Address, error) {
			return s.client.VirtualMachineAddresses(y, machine)
		},
	)
}
