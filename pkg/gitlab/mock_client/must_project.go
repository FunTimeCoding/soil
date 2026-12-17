package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/gitlab/project"
	"github.com/funtimecoding/soil/pkg/gitlab/types/project_query"
)

func (c *Client) MustProject(
	x context.Context,
	q *project_query.Query,
) *project.Project {
	result, e := c.Project(x, q)
	errors.PanicOnError(e)

	return result
}
