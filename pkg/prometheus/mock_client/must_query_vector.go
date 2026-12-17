package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustQueryVector(x context.Context, q string) float64 {
	result, e := c.QueryVector(x, q)
	errors.PanicOnError(e)

	return result
}
