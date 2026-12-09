package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Assign(
	_ context.Context,
	_ string,
	_ *jira.User,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
