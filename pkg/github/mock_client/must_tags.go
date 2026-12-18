package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/google/go-github/v93/github"
)

func (c *Client) MustTags(
	x context.Context,
	owner string,
	repository string,
) []*github.RepositoryTag {
	result, e := c.Tags(x, owner, repository)
	errors.PanicOnError(e)

	return result
}
