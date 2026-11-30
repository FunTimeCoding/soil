package service

import (
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) OpenIssues(project string) ([]*issue.Issue, error) {
	projects := s.project

	if project != "" {
		projects = []string{project}
	}

	if len(projects) == 0 {
		return nil, validation.New("no project given and none configured")
	}

	closed, e := s.closedStatus()

	if e != nil {
		return nil, e
	}

	return s.SearchIssues(NewestQuery(projects, closed), nil)
}
