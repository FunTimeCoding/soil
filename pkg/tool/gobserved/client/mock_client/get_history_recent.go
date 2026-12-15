package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetHistoryRecent(
	_ context.Context,
	_ *client.GetHistoryRecentParams,
) ([]client.HistoryRecord, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.History, nil
}
