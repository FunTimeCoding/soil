package base

import (
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/operation_clock"
)

func (s *Server) Refresh(issues ...*issue.Issue) {
	s.t.Helper()
	s.Jira.Issues = issues

	for _, w := range s.Daemon.Workers() {
		if c, okay := w.(*operation_clock.Clock); okay {
			c.Poll(s.t.Context())

			return
		}
	}

	s.t.Fatal("the daemon hands out no clock")
}
