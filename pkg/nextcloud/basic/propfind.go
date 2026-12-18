package basic

import (
	"context"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Propfind() error {
	_, e := c.requester.Bytes(
		context.Background(),
		request.New(webConstant.Propfind, ""),
	)

	return e
}
