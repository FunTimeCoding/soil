package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) CreateMeta(
	x context.Context,
	key string,
) (*jira.CreateMetaInfo, error) {
	result, r, e := c.client.Issue.GetCreateMetaWithContext(x, key)

	return result, WrapError(r, e)
}
