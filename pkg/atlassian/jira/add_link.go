package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) AddLink(
	x context.Context,
	link *jira.IssueLink,
) error {
	r, e := c.client.Issue.AddLinkWithContext(x, link)

	return WrapError(r, e)
}
