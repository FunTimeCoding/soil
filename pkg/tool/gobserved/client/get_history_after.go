package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetHistoryAfter(
	x context.Context,
	p *client.GetHistoryAfterParams,
) ([]client.HistoryRecord, error) {
	r, e := c.client.GetHistoryAfterWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New(
			"history after an identifier",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
