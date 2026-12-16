package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) HistoryFeed(
	x context.Context,
	after uint,
	limit int,
) (*feed.Page[client.HistoryRecord], error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	var result []client.HistoryRecord

	for _, r := range c.records {
		if uint(r.Identifier) > after && len(result) <= limit {
			result = append(result, r)
		}
	}

	return feed.Cut(result, after, limit, recordCursor), nil
}
