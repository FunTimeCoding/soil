package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreatePlatform(
	x context.Context,
	name string,
) (*platform.Platform, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*platform.Platform, error) {
			return s.client.CreatePlatform(y, name)
		},
	)
}
