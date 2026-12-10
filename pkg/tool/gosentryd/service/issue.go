package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Issue(
	x context.Context,
	identifier string,
) (*response.Issue, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*response.Issue, error) {
			return s.client.IssueByIdentifier(y, s.organization, identifier)
		},
	)
}
