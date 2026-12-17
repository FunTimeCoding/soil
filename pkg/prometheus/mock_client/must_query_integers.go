package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (c *Client) MustQueryIntegers(
	x context.Context,
	q string,
	t time.Time,
) map[string]int {
	result, e := c.QueryIntegers(x, q, t)
	errors.PanicOnError(e)

	return result
}
