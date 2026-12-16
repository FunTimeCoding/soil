package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetHistory(
	x context.Context,
	p *client.GetHistoryParams,
) ([]client.HistoryRecord, error) {
	if p.Name != nil {
		c.HistoryNamed = append(c.HistoryNamed, *p.Name)
	}

	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return c.historyRecords(p)
}
