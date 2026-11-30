package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) RemoveIntercept(intercept string) error {
	_, e := c.send(
		constant.LadybirdRemoveInterceptMethod,
		request.NewInterceptReference(intercept),
	)

	return e
}
