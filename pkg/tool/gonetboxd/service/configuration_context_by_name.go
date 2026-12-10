package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ConfigurationContextByName(
	x context.Context,
	n string,
) (*configuration_context.Context, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*configuration_context.Context, error) {
			return s.client.ConfigurationContext(y, n)
		},
	)
}
