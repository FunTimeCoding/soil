package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (c *Client) MustQueryFloat(
	x context.Context,
	q string,
	t time.Time,
) float64 {
	result, e := c.QueryFloat(x, q, t)
	errors.PanicOnError(e)

	return result
}
