package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
)

func (c *Client) Query(_ context.Context, query string) (*query_result.Result, error) {
	c.Asked = append(c.Asked, query)

	if c.Failure != nil {
		return nil, c.Failure
	}

	if c.Result == nil {
		return query_result.New(), nil
	}

	return c.Result, nil
}
