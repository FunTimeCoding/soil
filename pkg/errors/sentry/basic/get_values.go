package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/url"
)

func (c *Client) GetValues(
	x context.Context,
	path string,
	query url.Values,
	out any,
) error {
	return c.requester.Notation(x, request.Get(path).WithParameters(query), out)
}
