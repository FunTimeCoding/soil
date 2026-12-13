package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListPresences(x context.Context) ([]client.Presence, error) {
	r, e := c.client.ListPresencesWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list presences", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
