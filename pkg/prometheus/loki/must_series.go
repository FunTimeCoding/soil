package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSeries(x context.Context, series string) string {
	result, e := c.Series(x, series)
	errors.PanicOnError(e)

	return result
}
