package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetHistoryByIdentifier(
	x context.Context,
	p *client.GetHistoryByIdentifierParams,
) ([]client.HistoryRecord, error) {
	r, e := c.client.GetHistoryByIdentifierWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("history by identifier", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
