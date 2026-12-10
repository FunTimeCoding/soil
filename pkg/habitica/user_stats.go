package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/statistic"
)

func (c *Client) UserStats(x context.Context) (*statistic.Statistic, error) {
	result, e := c.user(x)

	if e != nil {
		return nil, e
	}

	return result.Stats, nil
}
