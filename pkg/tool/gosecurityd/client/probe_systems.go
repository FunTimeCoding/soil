package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ProbeSystems(
	x context.Context,
	host string,
) (*client.ProbeResult, error) {
	b := client.ProbeRequest{}

	if host != "" {
		b.Host = &host
	}

	r, e := c.client.ProbeSystemsWithResponse(x, b)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("probe systems", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
