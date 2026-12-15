package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetHistoryStatus(
	_ context.Context,
) (*client.HistoryStatus, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return &c.HistoryStatus, nil
}
