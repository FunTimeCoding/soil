package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListFavoritePages(
	x context.Context,
) ([]*client.ConfluencePage, error) {
	r, e := c.client.ListFavoritePagesWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("favorite pages", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
