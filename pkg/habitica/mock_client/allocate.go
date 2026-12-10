package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/statistic"
)

func (c *Client) Allocate(
	_ context.Context,
	_ string,
) (*statistic.Statistic, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.stats, nil
}
