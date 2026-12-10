package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Platforms(x context.Context) ([]*platform.Platform, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*platform.Platform, error) {
			return s.client.Platforms(y)
		},
	)
}
