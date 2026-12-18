package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustStatistic(x context.Context, query string) string {
	result, e := c.Statistic(x, query)
	errors.PanicOnError(e)

	return result
}
