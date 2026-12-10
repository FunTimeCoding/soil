package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Organizations(x context.Context) ([]response.Organization, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]response.Organization, error) {
			return s.client.Organizations(y)
		},
	)
}
