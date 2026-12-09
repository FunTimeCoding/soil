package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) UpdateNative(
	x context.Context,
	i *jira.Issue,
) error {
	_, r, e := c.client.Issue.UpdateWithContext(x, i)

	return WrapError(r, e)
}
