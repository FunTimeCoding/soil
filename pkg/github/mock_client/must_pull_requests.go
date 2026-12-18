package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/google/go-github/v93/github"
)

func (c *Client) MustPullRequests(
	x context.Context,
	owner string,
	name string,
) []*github.PullRequest {
	result, e := c.PullRequests(x, owner, name)
	errors.PanicOnError(e)

	return result
}
