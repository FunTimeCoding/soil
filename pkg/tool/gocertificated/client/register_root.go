package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) RegisterRoot(
	x context.Context,
	certificate string,
) (*client.AuthorityResponse, error) {
	r, e := c.client.PostRootWithResponse(
		x,
		client.PostRootJSONRequestBody{Certificate: certificate},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("register root", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
