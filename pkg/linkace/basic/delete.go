package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) Delete(
	x context.Context,
	path string,
) error {
	_, e := c.requester.Bytes(x, request.New(http.MethodDelete, path))

	return e
}
