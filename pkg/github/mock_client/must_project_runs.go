package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/run"
)

func (c *Client) MustProjectRuns(
	x context.Context,
	owner string,
	name string,
) []*run.Run {
	result, e := c.ProjectRuns(x, owner, name)
	errors.PanicOnError(e)

	return result
}
