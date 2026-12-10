package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SearchEvents(
	x context.Context,
	query string,
	project string,
	limit int,
	cursor string,
) (*page.Page[response.EventRow], error) {
	identifier, e := s.resolveProject(x, project)

	if e != nil {
		return nil, e
	}

	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*page.Page[response.EventRow], error) {
			return s.client.SearchEvents(
				y,
				s.organization,
				query,
				identifier,
				limit,
				cursor,
			)
		},
	)
}
