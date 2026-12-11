package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetSilences(
	x context.Context,
	p *client.GetSilencesParams,
) (*client.SilenceResult, error) {
	r, e := c.client.GetSilencesWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("silences", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
