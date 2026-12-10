package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Tunnels(x context.Context) ([]*tunnel.Tunnel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*tunnel.Tunnel, error) {
			return s.client.Tunnels(y)
		},
	)
}
