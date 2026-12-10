package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/lease"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Leases(
	x context.Context,
	phrase string,
) ([]*lease.Lease, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*lease.Lease, error) {
			return s.client.Leases(y, phrase)
		},
	)
}
