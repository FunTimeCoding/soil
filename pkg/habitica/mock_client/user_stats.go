package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/statistic"
)

func (c *Client) UserStats(context.Context) (*statistic.Statistic, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.stats, nil
}
