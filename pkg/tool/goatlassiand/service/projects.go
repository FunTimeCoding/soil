package service

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Projects(x context.Context) (*jira.ProjectList, error) {
	return peer.Guarded(x, s.jiraGuard, s.jira.Projects)
}
