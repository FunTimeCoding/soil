package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/generated/client"
)

func (c *Client) GetConcernStatistic(context.Context) (*client.ConcernStatistic, error) {
	c.Asked++

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.Statistic

	return &result, nil
}
