package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) UpdateComment(
	_ context.Context,
	_ string,
	_ *jira.Comment,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
