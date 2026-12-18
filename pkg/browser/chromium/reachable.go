package chromium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Reachable(x context.Context) error {
	_, e := c.requester.Bytes(x, request.Get(constant.ChromiumVersionPath))

	return e
}
