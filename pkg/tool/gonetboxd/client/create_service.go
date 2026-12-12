package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) CreateService(
	x context.Context,
	body client.CreateServiceRequest,
) (client.Service, error) {
	r, e := c.client.CreateServiceWithResponse(x, body)

	if e != nil {
		return client.Service{}, e
	}

	if r.JSON201 == nil {
		return client.Service{}, refusal.New(
			"create service",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON201, nil
}
