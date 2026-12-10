package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) CreateTab(
	x context.Context,
	background bool,
) (string, error) {
	r, e := c.send(x, constant.LadybirdCreateMethod, request.NewTab(background))

	if e != nil {
		return "", e
	}

	v := response.NewCreated()

	if f := notation.DecodeBytes(r, v); f != nil {
		return "", f
	}

	return v.Context, nil
}
