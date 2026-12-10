package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) TunnelTerminations(x context.Context) ([]*tunnel_termination.Termination, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*tunnel_termination.Termination, error) {
			return s.client.TunnelTerminations(y)
		},
	)
}
