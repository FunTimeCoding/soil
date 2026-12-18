package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) Delete(
	x context.Context,
	l string,
) error {
	q := request.Absolute(l)
	q.Method = http.MethodDelete
	_, e := c.requester.Bytes(x, q)

	return e
}
