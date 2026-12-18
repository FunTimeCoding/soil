package basic

import (
	"context"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) PostOldPath(
	x context.Context,
	path string,
	body string,
) error {
	_, e := c.old.Bytes(
		x,
		request.New(http.MethodPost, path).WithBody(
			webConstant.Object,
			[]byte(body),
		),
	)

	return e
}
