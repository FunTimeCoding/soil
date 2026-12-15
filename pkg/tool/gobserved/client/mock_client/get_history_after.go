package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetHistoryAfter(
	_ context.Context,
	p *client.GetHistoryAfterParams,
) ([]client.HistoryRecord, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	limit := reader.Page(p.Limit)
	result := make([]client.HistoryRecord, 0, limit)

	for _, r := range c.records {
		if r.Identifier > p.Identifier && len(result) < limit {
			result = append(result, r)
		}
	}

	return result, nil
}
