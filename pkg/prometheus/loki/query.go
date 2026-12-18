package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
)

func (c *Client) Query(x context.Context, query string) (*query_result.Result, error) {
	return c.basic.Query(x, query)
}
