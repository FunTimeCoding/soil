package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) Post(
	x context.Context,
	path string,
	body []byte,
) error {
	if c.verbose {
		console.Format("POST %s\n%s\n", path, body)
	}

	_, e := c.requester.Bytes(
		x,
		request.New(http.MethodPost, path).WithBody(webConstant.Object, body),
	)

	return e
}
