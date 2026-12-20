package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) PostParameterAddition(
	x context.Context,
	b client.AdditionRequest,
) (client.AdditionResponse, error) {
	r, e := c.client.PostParameterAdditionWithResponse(x, b)

	if e != nil {
		return client.AdditionResponse{}, e
	}

	if r.JSON200 == nil {
		return client.AdditionResponse{}, refusal.New(
			"parameter addition",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
