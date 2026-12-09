package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) GetV2Path(
	x context.Context,
	path string,
	out any,
) error {
	return c.requester.Notation(request.Get(path).WithContext(x), out)
}
