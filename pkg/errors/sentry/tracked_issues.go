package sentry

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) TrackedIssues(x context.Context) ([]*issue.Issue, error) {
	var result []*issue.Issue

	if c.organization == "" {
		return result, nil
	}

	for _, p := range c.projects {
		proj, e := c.Project(x, c.organization, p)

		if e != nil {
			return nil, e
		}

		issues, f := c.Issues(
			x,
			c.organization,
			proj.Identifier,
			constant.PeriodFortnight,
		)

		if f != nil {
			return nil, f
		}

		result = append(result, issues...)
	}

	return result, nil
}
