package pushover

import (
	"context"
	"github.com/funtimecoding/soil/pkg/pushover/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Reachable(x context.Context) error {
	_, e := c.requester.Bytes(
		x,
		request.Get(constant.Limits).WithParameter(
			constant.TokenParameter,
			c.token,
		),
	)

	return e
}
