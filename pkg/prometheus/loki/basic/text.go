package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Text(x context.Context, l string) (string, error) {
	if c.verbose {
		console.Format("GET %s\n", l)
	}

	b, e := c.requester.Bytes(x, request.Absolute(l))

	return string(b), e
}
