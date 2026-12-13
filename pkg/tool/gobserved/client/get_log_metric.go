package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetLogMetric(
	x context.Context,
	p *client.GetLogMetricParams,
) (*client.LogMetricResult, error) {
	r, e := c.client.GetLogMetricWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("log metric", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
