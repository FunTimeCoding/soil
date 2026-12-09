package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Bytes(
	x context.Context,
	l string,
) ([]byte, error) {
	return c.requester.Bytes(request.Absolute(l).WithContext(x))
}
