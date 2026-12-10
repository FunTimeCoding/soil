package jira

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
)

func (c *Client) CustomerInformation(x context.Context) (*models.InfoScheme, error) {
	result, _, e := c.service.Info.Get(x)

	return result, e
}
