package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) RemoveIntercept(
	x context.Context,
	intercept string,
) error {
	_, e := c.send(
		x,
		constant.LadybirdRemoveInterceptMethod,
		request.NewInterceptReference(intercept),
	)

	return e
}
