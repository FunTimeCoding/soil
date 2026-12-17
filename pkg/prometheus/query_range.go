package prometheus

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) QueryRange(
	x context.Context,
	q string,
	r v1.Range,
) (*query_result.Result, error) {
	v, w, n, e := c.client.QueryRange(x, q, r)

	if e != nil {
		return nil, e
	}

	return query_result.New(v, w, n), nil
}
