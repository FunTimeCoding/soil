package basic

import (
	"context"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) PostV2Path(
	x context.Context,
	path string,
	body string,
	out any,
) error {
	return c.requester.Notation(
		x,
		request.New(http.MethodPost, path).WithBody(
			webConstant.Object,
			[]byte(body),
		),
		out,
	)
}
