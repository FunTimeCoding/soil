package jira

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
)

func (c *Client) Desks(x context.Context) (*models.ServiceDeskPageScheme, error) {
	result, _, e := c.service.ServiceDesk.Gets(x, 0, 50)

	return result, e
}
