package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) UpdateComment(
	x context.Context,
	key string,
	comment *jira.Comment,
) error {
	_, r, e := c.client.Issue.UpdateCommentWithContext(x, key, comment)

	return WrapError(r, e)
}
