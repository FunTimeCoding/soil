package jira

import (
	"context"
	"fmt"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) SearchLimit(
	x context.Context,
	limit int,
	query string,
	a ...any,
) ([]*issue.Issue, error) {
	if len(a) > 0 {
		query = fmt.Sprintf(query, a...)
	}

	page, r, e := c.client.Issue.SearchV2JQLWithContext(
		x,
		query,
		&jira.SearchOptionsV2{Fields: []string{"*all"}, MaxResults: limit},
	)

	if e != nil {
		return nil, WrapError(r, e)
	}

	o, f := c.IssueOption(x)

	if f != nil {
		return nil, f
	}

	result := issue.NewSlice(page, o)

	return c.enrichMany(result), nil
}
