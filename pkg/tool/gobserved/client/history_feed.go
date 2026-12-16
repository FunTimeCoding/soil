package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) HistoryFeed(
	x context.Context,
	after uint,
	limit int,
) (*feed.Page[client.HistoryRecord], error) {
	r, e := c.client.GetHistoryWithResponse(
		x,
		&client.GetHistoryParams{After: new(int(after)), Limit: new(limit)},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("alert history", r.HTTPResponse, r.Body)
	}

	return feed.New(
		*r.JSON200,
		after,
		r.HTTPResponse.Header.Get(webConstant.LinkHeader) != "",
		recordCursor,
	), nil
}
