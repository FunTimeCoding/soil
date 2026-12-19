package basic

import (
	"context"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Propfind(x context.Context) error {
	_, e := c.requester.Bytes(x, request.New(webConstant.Propfind, ""))

	return e
}
