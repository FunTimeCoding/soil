package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) MustQueryRange(
	x context.Context,
	q string,
	r v1.Range,
) *query_result.Result {
	result, e := c.QueryRange(x, q, r)
	errors.PanicOnError(e)

	return result
}
