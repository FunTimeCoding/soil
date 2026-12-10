package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Projects(x context.Context) ([]response.Project, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]response.Project, error) {
			return s.client.OrganizationProjects(y, s.organization)
		},
	)
}
