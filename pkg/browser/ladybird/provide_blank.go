package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) ProvideBlank(
	x context.Context,
	identifier string,
) error {
	_, e := c.send(
		x,
		constant.LadybirdProvideMethod,
		request.NewProvided(identifier),
	)

	return e
}
