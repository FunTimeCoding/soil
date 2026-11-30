package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) AddIntercept(context string) (string, error) {
	r, e := c.send(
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
