package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) RequestAuthority(
	x context.Context,
	b client.PostAuthorityRequestJSONRequestBody,
) (*client.AuthorityRequestResponse, error) {
	r, e := c.client.PostAuthorityRequestWithResponse(x, b)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("request authority", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
