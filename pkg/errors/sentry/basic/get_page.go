package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/page_cursor"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/url"
)

func (c *Client) GetPage(
	x context.Context,
	path string,
	query url.Values,
	out any,
) (string, error) {
	h, e := c.requester.NotationHeader(
		request.Get(path).WithParameters(query).WithContext(x),
		out,
	)

	if e != nil {
		return "", e
	}

	return page_cursor.Next(h.Get(webConstant.LinkHeader))
}
