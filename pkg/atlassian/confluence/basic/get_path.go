package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) GetPath(
	x context.Context,
	path string,
	out any,
) error {
	return c.old.Notation(x, request.Get(path), out)
}
