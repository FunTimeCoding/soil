package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) UpdateService(
	x context.Context,
	identifier int64,
	body client.UpdateServiceRequest,
) (client.Service, error) {
	r, e := c.client.UpdateServiceWithResponse(x, identifier, body)

	if e != nil {
		return client.Service{}, e
	}

	if r.JSON200 == nil {
		return client.Service{}, refusal.New(
			"update service",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
