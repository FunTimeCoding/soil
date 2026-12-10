package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) OrganizationProjects(
	_ context.Context,
	_ string,
) ([]response.Project, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.projects, nil
}
