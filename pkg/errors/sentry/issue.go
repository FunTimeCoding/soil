package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
	"github.com/funtimecoding/soil/pkg/errors/sentry/types/issue_query"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (c *Client) Issue(
	x context.Context,
	q *issue_query.Query,
) (*issue.Issue, error) {
	s := q.Criteria()

	if s.Organization == "" {
		return nil, validation.New(constant.IssueOrganizationMissing)
	}

	switch s.Criterion {
	case constant.IssueIdentifierCriterion:
		var result response.Issue

		if e := c.basic.Get(
			x,
			fmt.Sprintf(
				"organizations/%s/issues/%s",
				s.Organization,
				s.Identifier,
			),
			nil,
			&result,
		); e != nil {
			return nil, e
		}

		return issue.New(&result), nil
	case constant.IssueShortCriterion:
		var result response.ShortIdentifier

		if e := c.basic.Get(
			x,
			fmt.Sprintf(
				"organizations/%s/shortids/%s/",
				s.Organization,
				s.Short,
			),
			nil,
			&result,
		); e != nil {
			return nil, e
		}

		return issue.New(&result.Group), nil
	default:
		return nil, validation.New(constant.IssueQueryUnset)
	}
}
