package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Releases(
	x context.Context,
	query string,
	limit int,
) ([]response.Release, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]response.Release, error) {
			return s.client.Releases(y, s.organization, query, limit)
		},
	)
}
