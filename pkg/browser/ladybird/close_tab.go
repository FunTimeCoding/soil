package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) CloseTab(
	x context.Context,
	context string,
) error {
	_, e := c.send(x, constant.LadybirdCloseMethod, request.NewTarget(context))

	return e
}
