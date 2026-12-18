package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/pull_request"
)

func (c *Client) MustBranchRequest(
	x context.Context,
	owner string,
	repository string,
	branch string,
) *pull_request.Request {
	result, e := c.BranchRequest(x, owner, repository, branch)
	errors.PanicOnError(e)

	return result
}
