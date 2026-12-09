package service

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Project(
	x context.Context,
	key string,
) (*jira.Project, error) {
	return peer.Guarded(
		x,
		s.jiraGuard,
		func(y context.Context) (*jira.Project, error) {
			return s.jira.Project(y, key)
		},
	)
}
