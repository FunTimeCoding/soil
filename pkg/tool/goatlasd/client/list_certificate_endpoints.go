package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListCertificateEndpoints(
	x context.Context,
) ([]client.CertificateEndpoint, error) {
	r, e := c.client.ListCertificateEndpointsWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New(
			"list certificate endpoints",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
