package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetCallers(
	x context.Context,
	p *client.GetCallersParams,
) (client.Callers, error) {
	r, e := c.client.GetCallersWithResponse(x, p)

	if e != nil {
		return client.Callers{}, e
	}

	if r.JSON200 == nil {
		return client.Callers{}, refusal.New(
			"list callers",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
