package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateTunnelGroup(
	x context.Context,
	name string,
) (*tunnel_group.Group, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*tunnel_group.Group, error) {
			return s.client.CreateTunnelGroup(y, name)
		},
	)
}
