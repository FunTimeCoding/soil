package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/impression_call"
	"time"
)

func (c *Client) PostImpressions(
	x context.Context,
	content string,
	source string,
	capturedAt time.Time,
) error {
	if e := x.Err(); e != nil {
		return e
	}

	if c.Failure != nil {
		return c.Failure
	}

	c.Impressions = append(
		c.Impressions,
		impression_call.Call{
			Content:    content,
			Source:     source,
			CapturedAt: capturedAt,
		},
	)

	return nil
}
