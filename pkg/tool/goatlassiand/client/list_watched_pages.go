package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListWatchedPages(
	x context.Context,
) ([]*client.ConfluencePage, error) {
	r, e := c.client.ListWatchedPagesWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("watched pages", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
