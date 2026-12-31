package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListAuthorityRequests(
	x context.Context,
) ([]client.AuthorityRequestResponse, error) {
	r, e := c.client.GetAuthorityRequestsWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New(
			"list authority requests",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
