package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) MustOrganizationProjects(
	x context.Context,
	organization string,
) []response.Project {
	result, e := c.OrganizationProjects(x, organization)
	errors.PanicOnError(e)

	return result
}
