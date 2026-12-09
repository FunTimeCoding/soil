package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) searchClosed(
	x context.Context,
	query string,
	closed string,
) ([]*issue.Issue, error) {
	return peer.Guarded(
		x,
		s.jiraGuard,
		func(y context.Context) ([]*issue.Issue, error) {
			return s.jira.Search(y, query, closed)
		},
	)
}
