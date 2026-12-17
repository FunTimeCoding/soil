package prometheus

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"time"
)

func (c *Client) Query(
	x context.Context,
	q string,
	t time.Time,
) (*query_result.Result, error) {
	v, w, n, e := c.client.Query(x, q, t)

	if e != nil {
		return nil, e
	}

	return query_result.New(v, w, n), nil
}
