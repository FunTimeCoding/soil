package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListAuthorities(
	x context.Context,
) ([]client.AuthorityResponse, error) {
	r, e := c.client.GetAuthoritiesWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list authorities", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
