package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) CheckCertificate(
	x context.Context,
	p *client.GetCheckParams,
) (*certificate_check.Check, error) {
	r, e := c.client.GetCheckWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("check certificate", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
