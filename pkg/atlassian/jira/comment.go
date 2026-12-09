package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Comment(
	x context.Context,
	key string,
	body string,
) error {
	_, r, e := c.client.Issue.AddCommentWithContext(
		x,
		key,
		&jira.Comment{Body: body},
	)

	return WrapError(r, e)
}
