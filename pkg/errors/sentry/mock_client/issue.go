package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
	"github.com/funtimecoding/soil/pkg/errors/sentry/types/issue_query"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (c *Client) Issue(
	_ context.Context,
	q *issue_query.Query,
) (*issue.Issue, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	s := q.Criteria()

	if s.Organization == "" {
		return nil, validation.New(constant.IssueOrganizationMissing)
	}

	switch s.Criterion {
	case constant.IssueIdentifierCriterion:
		if i := c.issueIndex(s.Identifier); i >= 0 {
			return issue.New(c.issues[i]), nil
		}

		return nil, not_found.New("issue", s.Identifier)
	case constant.IssueShortCriterion:
		for _, i := range c.issues {
			if i.ShortIdentifier == s.Short {
				return issue.New(i), nil
			}
		}

		return nil, not_found.New("issue", s.Short)
	default:
		return nil, validation.New(constant.IssueQueryUnset)
	}
}
