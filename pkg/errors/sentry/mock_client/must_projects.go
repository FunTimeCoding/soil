package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) MustProjects(x context.Context) []response.Project {
	result, e := c.Projects(x)
	errors.PanicOnError(e)

	return result
}
