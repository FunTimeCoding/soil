package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetLogMetric(
	_ context.Context,
	p *client.GetLogMetricParams,
) (*client.LogMetricResult, error) {
	c.LogMetricAsked = append(c.LogMetricAsked, *p)

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.LogMetric

	return &result, nil
}
