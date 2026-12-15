package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"slices"
)

func (c *Client) GetHistory(
	_ context.Context,
	p *client.GetHistoryParams,
) ([]client.HistoryRecord, error) {
	c.HistoryNamed = append(c.HistoryNamed, p.Name)

	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	result := []client.HistoryRecord{}

	for _, r := range slices.Backward(c.records) {
		if r.Name == p.Name {
			result = append(result, r)
		}
	}

	return result, nil
}
