package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Get(
	x context.Context,
	l string,
	out any,
) error {
	return c.requester.Notation(request.Absolute(l).WithContext(x), out)
}
