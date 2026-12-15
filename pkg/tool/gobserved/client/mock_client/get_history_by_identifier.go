package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"slices"
)

func (c *Client) GetHistoryByIdentifier(
	_ context.Context,
	p *client.GetHistoryByIdentifierParams,
) ([]client.HistoryRecord, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	wanted := reader.Identifiers(p.Identifier)
	result := make([]client.HistoryRecord, 0, len(wanted))

	for _, r := range c.records {
		if slices.Contains(wanted, uint(r.Identifier)) {
			result = append(result, r)
		}
	}

	return result, nil
}
