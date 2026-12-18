package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Get(
	x context.Context,
	l string,
	out any,
) error {
	if c.verbose {
		console.Format("GET %s\n", l)
	}

	return c.requester.Notation(x, request.Absolute(l), out)
}
