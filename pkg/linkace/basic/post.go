package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) Post(
	x context.Context,
	path string,
	body any,
	out any,
) error {
	return c.requester.Notation(
		x,
		request.New(http.MethodPost, path).WithNotation(body),
		out,
	)
}
