package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeleteTag(
	x context.Context,
	owner string,
	repository string,
	name string,
) {
	errors.PanicOnError(c.DeleteTag(x, owner, repository, name))
}
