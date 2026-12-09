package jira

import "context"

func (c *Client) Unassign(
	x context.Context,
	key string,
) error {
	r, e := c.client.Issue.UpdateAssigneeWithContext(x, key, nil)

	return WrapError(r, e)
}
