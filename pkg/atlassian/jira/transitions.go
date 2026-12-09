package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Transitions(
	x context.Context,
	key string,
) ([]jira.Transition, error) {
	result, r, e := c.client.Issue.GetTransitionsWithContext(x, key)

	return result, WrapError(r, e)
}
