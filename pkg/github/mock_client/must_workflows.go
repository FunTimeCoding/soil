package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/workflow"
)

func (c *Client) MustWorkflows(
	x context.Context,
	owner string,
	name string,
) []*workflow.Workflow {
	result, e := c.Workflows(x, owner, name)
	errors.PanicOnError(e)

	return result
}
