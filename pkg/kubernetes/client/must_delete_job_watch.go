package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeleteJobWatch(
	x context.Context,
	namespace string,
	name string,
) {
	errors.Panic(c.DeleteJobWatch(x, namespace, name))
}
