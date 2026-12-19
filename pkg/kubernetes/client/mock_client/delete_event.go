package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
)

func (c *Client) DeleteEvent(_ context.Context, _ *filter.Filter) error {
	return c.Failure
}
