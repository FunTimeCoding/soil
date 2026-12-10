package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) Navigate(
	x context.Context,
	context string,
	locator string,
) error {
	_, e := c.exchange(
		x,
		constant.LadybirdNavigateMethod,
		request.NewNavigate(context, locator),
		navigationRefusal(locator),
	)

	return e
}
