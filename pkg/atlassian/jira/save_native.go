package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) SaveNative(
	x context.Context,
	i *jira.Issue,
) (*issue.Issue, error) {
	o, e := c.IssueOption(x)

	if e != nil {
		return nil, e
	}

	result, r, f := c.client.Issue.UpdateWithContext(x, i)

	if f != nil {
		return nil, WrapError(r, f)
	}

	return c.enrichOne(issue.New(result, o)), nil
}
