package n8n

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Get(
	x context.Context,
	path string,
) string {
	result, e := c.requester.Bytes(x, request.Get(path))
	errors.PanicOnError(e)

	return string(result)
}
