package service

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SearchUsers(
	x context.Context,
	query string,
) ([]jira.User, error) {
	return peer.Guarded(
		x,
		s.jiraGuard,
		func(y context.Context) ([]jira.User, error) {
			return s.jira.FindUsers(y, query)
		},
	)
}
