package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetLogs(
	x context.Context,
	p *client.GetLogsParams,
) (*client.LogResult, error) {
	r, e := c.client.GetLogsWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("log lines", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
