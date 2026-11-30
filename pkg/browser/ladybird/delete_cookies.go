package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"net/http"
)

func (c *Client) DeleteCookies(context string) error {
	if e := c.classic(
		http.MethodPost,
		constant.LadybirdWindowRoute,
		request.NewWindow(context),
	); e != nil {
		return e
	}

	return c.classic(http.MethodDelete, constant.LadybirdCookieRoute, nil)
}
