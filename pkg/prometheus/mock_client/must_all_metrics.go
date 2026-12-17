package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustAllMetrics(x context.Context) []string {
	result, e := c.AllMetrics(x)
	errors.PanicOnError(e)

	return result
}
