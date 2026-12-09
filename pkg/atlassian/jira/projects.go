package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Projects(x context.Context) (*jira.ProjectList, error) {
	result, r, e := c.client.Project.GetListWithContext(x)

	return result, WrapError(r, e)
}
