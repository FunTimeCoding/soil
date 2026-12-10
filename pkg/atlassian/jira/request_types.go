package jira

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
)

func (c *Client) RequestTypes(
	x context.Context,
	desk int,
	group int,
) (*models.ProjectRequestTypePageScheme, error) {
	result, _, e := c.service.Request.Type.Gets(x, desk, group, 0, 50)

	return result, e
}
