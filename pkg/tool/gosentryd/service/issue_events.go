package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) IssueEvents(
	x context.Context,
	identifier string,
	query string,
	limit int,
	cursor string,
) (*page.Page[response.Event], error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*page.Page[response.Event], error) {
			return s.client.IssueEvents(
				y,
				s.organization,
				identifier,
				query,
				limit,
				cursor,
			)
		},
	)
}
