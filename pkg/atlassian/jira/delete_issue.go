package jira

import "context"

func (c *Client) DeleteIssue(
	x context.Context,
	key string,
) error {
	r, e := c.client.Issue.DeleteWithContext(x, key)

	return WrapError(r, e)
}
