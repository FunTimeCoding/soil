package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Assign(
	x context.Context,
	key string,
	u *jira.User,
) error {
	r, e := c.client.Issue.UpdateAssigneeWithContext(x, key, u)

	return WrapError(r, e)
}
