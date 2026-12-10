package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"net/http"
)

func (c *Client) DeleteCookies(
	x context.Context,
	context string,
) error {
	if e := c.classic(
		x,
		http.MethodPost,
		constant.LadybirdWindowRoute,
		request.NewWindow(context),
	); e != nil {
		return e
	}

	return c.classic(x, http.MethodDelete, constant.LadybirdCookieRoute, nil)
}
