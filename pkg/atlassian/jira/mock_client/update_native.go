package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) UpdateNative(
	_ context.Context,
	_ *jira.Issue,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
