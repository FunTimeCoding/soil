package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetHistoryStatus(
	x context.Context,
) (*client.HistoryStatus, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	result := &client.HistoryStatus{TotalRecords: len(c.records)}

	for _, r := range c.records {
		result.LatestIdentifier = max(result.LatestIdentifier, r.Identifier)
	}

	return result, nil
}
