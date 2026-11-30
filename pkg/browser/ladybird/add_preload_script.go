package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) AddPreloadScript(
	declaration string,
	channel string,
) error {
	_, e := c.send(
		constant.LadybirdPreloadMethod,
		request.NewPreload(declaration, channel),
	)

	return e
}
