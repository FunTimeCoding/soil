package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) CompleteAuthority(
	x context.Context,
	name string,
	certificate string,
) (*client.AuthorityResponse, error) {
	r, e := c.client.PostAuthorityRequestCertificateWithResponse(
		x,
		name,
		client.PostAuthorityRequestCertificateJSONRequestBody{
			Certificate: certificate,
		},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("complete authority", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
