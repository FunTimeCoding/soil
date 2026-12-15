package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetHistoryStatus(
	x context.Context,
) (*client.HistoryStatus, error) {
	r, e := c.client.GetHistoryStatusWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("history status", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
