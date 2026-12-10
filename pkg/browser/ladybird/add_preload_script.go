package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) AddPreloadScript(
	x context.Context,
	declaration string,
	channel string,
) error {
	_, e := c.send(
		x,
		constant.LadybirdPreloadMethod,
		request.NewPreload(declaration, channel),
	)

	return e
}
