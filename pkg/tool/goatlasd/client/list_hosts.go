package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListHosts(x context.Context) ([]client.Host, error) {
	r, e := c.client.ListHostsWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list places", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
