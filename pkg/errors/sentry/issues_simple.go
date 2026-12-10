package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
	"slices"
)

func (c *Client) IssuesSimple(
	x context.Context,
	organization string,
	projects []string,
	verbose bool,
) ([]*issue.Issue, error) {
	all, e := c.OrganizationProjects(x, organization)

	if e != nil {
		return nil, e
	}

	var selected []response.Project

	for _, j := range all {
		if slices.Contains(projects, j.Name) {
			selected = append(selected, j)
		}
	}

	var result []*issue.Issue

	for _, p := range selected {
		if verbose {
			fmt.Printf("Project: %s\n", p.Name)
		}

		issues, f := c.Issues(
			x,
			organization,
			p.Identifier,
			constant.PeriodFortnight,
		)

		if f != nil {
			return nil, f
		}

		result = append(result, issues...)
	}

	return result, nil
}
