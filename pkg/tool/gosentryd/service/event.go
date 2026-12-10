package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Event(
	x context.Context,
	project string,
	identifier string,
) (*response.Event, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*response.Event, error) {
			return s.client.Event(y, s.organization, project, identifier)
		},
	)
}
