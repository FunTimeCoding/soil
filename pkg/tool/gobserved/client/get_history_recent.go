package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetHistoryRecent(
	x context.Context,
	p *client.GetHistoryRecentParams,
) ([]client.HistoryRecord, error) {
	r, e := c.client.GetHistoryRecentWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("recent history", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
