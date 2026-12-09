package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustNewIssueUnverified(
	x context.Context,
	projectKey string,
	issueType string,
	summary string,
	description string,
) *jira.Issue {
	result, e := c.NewIssueUnverified(
		x,
		projectKey,
		issueType,
		summary,
		description,
	)
	errors.PanicOnError(e)

	return result
}
