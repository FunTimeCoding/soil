package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) UpdateAddress(
	x context.Context,
	identifier int64,
	body client.UpdateAddressRequest,
) (client.Address, error) {
	r, e := c.client.UpdateAddressWithResponse(x, identifier, body)

	if e != nil {
		return client.Address{}, e
	}

	if r.JSON200 == nil {
		return client.Address{}, refusal.New(
			"update address",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
