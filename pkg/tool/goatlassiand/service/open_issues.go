package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) OpenIssues(
	x context.Context,
	project string,
) ([]*issue.Issue, error) {
	projects := s.project

	if project != "" {
		projects = []string{project}
	}

	if len(projects) == 0 {
		return nil, validation.New("no project given and none configured")
	}

	closed, e := s.closedStatus(x)

	if e != nil {
		return nil, e
	}

	return s.SearchIssues(x, NewestQuery(projects, closed), nil)
}
