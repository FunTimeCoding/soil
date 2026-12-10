package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/cron"
)

func (c *Client) Cron(context.Context) (*cron.Cron, error) {
	if c.Failure != nil {
		return cron.Stub(), c.Failure
	}

	return cron.New(), nil
}
