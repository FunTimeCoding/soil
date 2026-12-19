package instance_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
)

func Guarded[C face.Closer, T any](
	x context.Context,
	c *Client[C],
	call func(context.Context, C) (T, error),
) (T, error) {
	return peer.Guarded(
		x,
		c.guard,
		func(y context.Context) (T, error) { return call(y, c.client) },
	)
}
