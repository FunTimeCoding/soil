package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) Subscribe(
	x context.Context,
	events ...string,
) error {
	_, e := c.send(
		x,
		constant.LadybirdSubscribeMethod,
		request.NewSubscribe(events),
	)

	return e
}
