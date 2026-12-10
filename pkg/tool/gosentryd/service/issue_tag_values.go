package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) IssueTagValues(
	x context.Context,
	identifier string,
	tag string,
	limit int,
) ([]response.TagValue, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]response.TagValue, error) {
			return s.client.IssueTagValues(
				y,
				s.organization,
				identifier,
				tag,
				limit,
			)
		},
	)
}
