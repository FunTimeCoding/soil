package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Fields(x context.Context) ([]jira.Field, error) {
	result, r, e := c.client.Field.GetListWithContext(x)

	return result, WrapError(r, e)
}
