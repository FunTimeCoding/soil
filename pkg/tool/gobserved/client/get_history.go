package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetHistory(
	x context.Context,
	p *client.GetHistoryParams,
) ([]client.HistoryRecord, error) {
	r, e := c.client.GetHistoryWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("alert history", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
