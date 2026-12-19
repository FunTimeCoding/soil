package instance_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
)

func Attempt[C face.Closer](
	x context.Context,
	c *Client[C],
	call func(context.Context, C) error,
) error {
	return c.guard.Attempt(
		x,
		func(y context.Context) error { return call(y, c.client) },
	)
}
