package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) FindUsers(
	x context.Context,
	query string,
) ([]jira.User, error) {
	users, r, e := c.client.User.FindWithContext(x, query)

	if e != nil {
		return nil, WrapError(r, e)
	}

	return users, nil
}
