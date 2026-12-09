package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) Issue(
	x context.Context,
	key string,
) (*issue.Issue, error) {
	o, e := c.IssueOption(x)

	if e != nil {
		return nil, e
	}

	result, r, f := c.client.Issue.GetWithContext(
		x,
		key,
		&jira.GetQueryOptions{},
	)

	if f != nil {
		return nil, WrapError(r, f)
	}

	return issue.New(result, o), nil
}
