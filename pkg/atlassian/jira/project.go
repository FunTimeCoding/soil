package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Project(
	x context.Context,
	key string,
) (*jira.Project, error) {
	result, r, e := c.client.Project.GetWithContext(x, key)

	return result, WrapError(r, e)
}
