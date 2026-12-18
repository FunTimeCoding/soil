package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Get(
	x context.Context,
	path string,
	params map[string]string,
	out any,
) error {
	q := request.Get(path)

	for k, v := range params {
		q.WithParameter(k, v)
	}

	return c.requester.Notation(x, q, out)
}
