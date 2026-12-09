package jira

import "context"

func (c *Client) DeleteComment(
	x context.Context,
	key string,
	identifier string,
) error {
	return WrapError(
		nil,
		c.client.Issue.DeleteCommentWithContext(x, key, identifier),
	)
}
