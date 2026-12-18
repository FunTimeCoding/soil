package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeleteRun(
	x context.Context,
	owner string,
	name string,
	run int64,
) {
	errors.PanicOnError(c.DeleteRun(x, owner, name, run))
}
