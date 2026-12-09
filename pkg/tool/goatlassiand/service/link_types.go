package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/link_type"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) LinkTypes(x context.Context) ([]link_type.Type, error) {
	return peer.Guarded(x, s.jiraGuard, s.jira.LinkTypes)
}
