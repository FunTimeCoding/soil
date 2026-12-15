package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetHistory(
	_ context.Context,
	p *client.GetHistoryParams,
) ([]client.HistoryRecord, error) {
	c.HistoryNamed = append(c.HistoryNamed, p.Name)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.History, nil
}
