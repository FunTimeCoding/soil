package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/google/go-github/v93/github"
)

func (c *Client) MustProjectIssues(
	x context.Context,
	owner string,
	name string,
) []*github.Issue {
	result, e := c.ProjectIssues(x, owner, name)
	errors.PanicOnError(e)

	return result
}
