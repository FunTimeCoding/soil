package jira

import "context"

func (c *Client) DeleteLink(
	x context.Context,
	identifier string,
) error {
	r, e := c.client.Issue.DeleteLinkWithContext(x, identifier)

	return WrapError(r, e)
}
