package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) PhysicalAddresses(x context.Context) ([]*physical_address.Address, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*physical_address.Address, error) {
			return s.client.PhysicalAddresses(y)
		},
	)
}
