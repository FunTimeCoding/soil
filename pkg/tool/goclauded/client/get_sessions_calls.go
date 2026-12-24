package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetSessionsCalls(
	x context.Context,
	params *client.GetSessionsCallsParams,
) (*client.CallsResponse, error) {
	r, e := c.generated.GetSessionsCallsWithResponse(x, params)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("get sessions calls", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
