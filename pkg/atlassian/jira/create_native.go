package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) CreateNative(
	x context.Context,
	i *jira.Issue,
) (*issue.Issue, error) {
	result, r, e := c.client.Issue.CreateWithContext(x, i)

	if e != nil {
		return nil, WrapError(r, e)
	}

	v, f := c.Issue(x, result.Key)

	if f != nil {
		return nil, f
	}

	return c.enrichOne(v), nil
}
