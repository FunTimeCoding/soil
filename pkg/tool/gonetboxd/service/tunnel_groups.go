package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) TunnelGroups(x context.Context) ([]*tunnel_group.Group, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*tunnel_group.Group, error) {
			return s.client.TunnelGroups(y)
		},
	)
}
