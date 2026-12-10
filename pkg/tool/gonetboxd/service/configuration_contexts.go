package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ConfigurationContexts(x context.Context) ([]*configuration_context.Context, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*configuration_context.Context, error) {
			return s.client.ConfigurationContexts(y)
		},
	)
}
