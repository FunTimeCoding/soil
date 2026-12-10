package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UpdateIssue(
	x context.Context,
	identifier string,
	status string,
	assignedTo string,
) (*response.Issue, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*response.Issue, error) {
			return s.client.UpdateIssue(
				y,
				s.organization,
				identifier,
				status,
				assignedTo,
			)
		},
	)
}
