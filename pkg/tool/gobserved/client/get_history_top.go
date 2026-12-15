package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetHistoryTop(
	x context.Context,
	p *client.GetHistoryTopParams,
) ([]client.HistoryTop, error) {
	r, e := c.client.GetHistoryTopWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("most frequent alerts", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
