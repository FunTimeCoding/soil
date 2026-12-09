package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SearchIssues(
	x context.Context,
	query string,
	limit *int,
) ([]*issue.Issue, error) {
	return peer.Guarded(
		x,
		s.jiraGuard,
		func(y context.Context) ([]*issue.Issue, error) {
			if limit != nil {
				return s.jira.SearchLimit(y, *limit, query)
			}

			return s.jira.Search(y, query)
		},
	)
}
