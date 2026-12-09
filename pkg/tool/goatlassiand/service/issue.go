package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Issue(
	x context.Context,
	key string,
) (*issue.Issue, error) {
	return peer.Guarded(
		x,
		s.jiraGuard,
		func(y context.Context) (*issue.Issue, error) {
			return s.jira.Issue(y, key)
		},
	)
}
