package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateTunnel(
	x context.Context,
	name string,
	encapsulation string,
	group string,
) (*tunnel.Tunnel, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*tunnel.Tunnel, error) {
			g, e := s.client.TunnelGroup(y, group)

			if e != nil {
				return nil, e
			}

			return s.client.CreateTunnel(y, name, encapsulation, g)
		},
	)
}
