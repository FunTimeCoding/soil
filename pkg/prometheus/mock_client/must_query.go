package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"time"
)

func (c *Client) MustQuery(
	x context.Context,
	q string,
	t time.Time,
) *query_result.Result {
	result, e := c.Query(x, q, t)
	errors.PanicOnError(e)

	return result
}
