package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) AddIntercept(
	x context.Context,
	context string,
) (string, error) {
	r, e := c.send(
		x,
		constant.LadybirdAddInterceptMethod,
		request.NewIntercept(context),
	)

	if e != nil {
		return "", e
	}

	v := response.NewCreated()

	if f := notation.DecodeBytes(r, v); f != nil {
		return "", f
	}

	return v.Intercept, nil
}
