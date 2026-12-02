package sentry

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) OrganizationProjects(organization string) ([]response.Project, error) {
	return readAll[response.Project](
		c.basic,
		fmt.Sprintf("organizations/%s/projects", organization),
		nil,
	)
}
