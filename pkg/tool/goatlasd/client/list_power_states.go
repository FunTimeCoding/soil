package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListPowerStates(x context.Context) ([]client.PowerState, error) {
	r, e := c.client.ListPowerStatesWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list presences", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
