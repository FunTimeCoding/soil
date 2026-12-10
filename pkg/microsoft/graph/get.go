package graph

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/url"
)

func (c *Client) Get(
	x context.Context,
	path string,
	v url.Values,
	out any,
) error {
	return c.requester.Notation(
		request.Get(path).WithParameters(v).WithContext(x),
		out,
	)
}
