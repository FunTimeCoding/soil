package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListHostEntries(
	x context.Context,
	host string,
) ([]client.Entry, error) {
	r, e := c.client.ListHostEntriesWithResponse(
		x,
		&client.ListHostEntriesParams{Host: host},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("host entries", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
