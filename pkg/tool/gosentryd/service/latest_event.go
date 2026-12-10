package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) LatestEvent(
	x context.Context,
	issue string,
) (*response.Event, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*response.Event, error) {
			return s.client.LatestEvent(y, s.organization, issue)
		},
	)
}
