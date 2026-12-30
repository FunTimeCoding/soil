package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) PutAuthorityCertificate(
	x context.Context,
	b client.PutAuthorityCertificateJSONRequestBody,
) (*client.AuthorityCertificateKey, error) {
	r, e := c.client.PutAuthorityCertificateWithResponse(x, b)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New(
			"put authority certificate",
			r.HTTPResponse,
			r.Body,
		)
	}

	return r.JSON200, nil
}
