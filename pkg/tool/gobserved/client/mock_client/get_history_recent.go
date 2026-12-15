package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"slices"
)

func (c *Client) GetHistoryRecent(
	_ context.Context,
	_ *client.GetHistoryRecentParams,
) ([]client.HistoryRecord, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return slices.Clone(c.records), nil
}
