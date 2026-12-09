package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
)

func (s *Service) newest(
	x context.Context,
	closed string,
) ([]*issue.Issue, error) {
	if !s.HasProject() {
		return nil, nil
	}

	return s.SearchIssues(
		x,
		NewestQuery(s.project, closed),
		new(constant.NewestLimit),
	)
}
