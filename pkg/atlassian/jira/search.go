package jira

import (
	"context"
	"fmt"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) Search(
	x context.Context,
	query string,
	a ...any,
) ([]*issue.Issue, error) {
	if len(a) > 0 {
		query = fmt.Sprintf(query, a...)
	}

	o, f := c.IssueOption(x)

	if f != nil {
		return nil, f
	}

	var result []*issue.Issue
	var token string

	for {
		page, r, e := c.client.Issue.SearchV2JQLWithContext(
			x,
			query,
			&jira.SearchOptionsV2{
				NextPageToken: token,
				Fields:        []string{"*all"},
				MaxResults:    constant.JiraSearchLimit,
				Expand:        constant.JiraChangelogExpand,
			},
		)

		if e != nil {
			return nil, WrapError(r, e)
		}

		result = append(result, issue.NewSlice(page, o)...)

		if r.NextPageToken == "" {
			break
		}

		if r.NextPageToken == token {
			return nil, fmt.Errorf(
				"pagination token did not advance: %s",
				token,
			)
		}

		token = r.NextPageToken
	}

	return c.enrichMany(result), nil
}
