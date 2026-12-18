package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
)

func (c *Client) MustQuery(x context.Context, query string) *query_result.Result {
	result, e := c.Query(x, query)
	errors.PanicOnError(e)

	return result
}
