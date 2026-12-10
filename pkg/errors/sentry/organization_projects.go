package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) OrganizationProjects(
	x context.Context,
	organization string,
) ([]response.Project, error) {
	return readAll[response.Project](
		x,
		c.basic,
		fmt.Sprintf("organizations/%s/projects", organization),
		nil,
	)
}
