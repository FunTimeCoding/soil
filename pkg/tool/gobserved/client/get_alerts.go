package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetAlerts(
	x context.Context,
	p *client.GetAlertsParams,
) (*client.AlertResult, error) {
	r, e := c.client.GetAlertsWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("alerts", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
