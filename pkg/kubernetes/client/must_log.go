package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustLog(
	x context.Context,
	namespace string,
	pod string,
	container string,
) string {
	result, e := c.Log(x, namespace, pod, container)
	errors.PanicOnError(e)

	return result
}
