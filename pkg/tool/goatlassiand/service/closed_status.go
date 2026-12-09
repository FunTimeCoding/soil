package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/query"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (s *Service) closedStatus(x context.Context) (string, error) {
	o, e := peer.Guarded(x, s.jiraGuard, s.jira.IssueOption)

	if e != nil {
		return "", e
	}

	return join.Comma(query.Quote(o.ClosedStatus)), nil
}
