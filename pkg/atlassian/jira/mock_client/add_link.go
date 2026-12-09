package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) AddLink(
	_ context.Context,
	_ *jira.IssueLink,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
