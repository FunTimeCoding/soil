package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) User(x context.Context) (*jira.User, error) {
	result, r, e := c.client.User.GetSelfWithContext(x)

	return result, WrapError(r, e)
}
