package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetLogs(
	x context.Context,
	p *client.GetLogsParams,
) (*client.LogResult, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	c.LogsAsked = append(c.LogsAsked, *p)

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.Logs[p.Query]

	return &result, nil
}
