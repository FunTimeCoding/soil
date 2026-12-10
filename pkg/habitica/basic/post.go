package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
	"net/url"
)

func (c *Client) Post(
	x context.Context,
	path string,
	v url.Values,
	body any,
	out any,
) error {
	q := request.New(http.MethodPost, path).WithContext(x).WithParameters(v)

	if body != nil {
		q.WithNotation(body)
	}

	return c.unwrap(q, out)
}
