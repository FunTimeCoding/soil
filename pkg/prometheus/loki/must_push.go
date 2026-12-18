package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustPush(
	x context.Context,
	labels map[string]string,
	lines ...string,
) {
	errors.PanicOnError(c.Push(x, labels, lines...))
}
