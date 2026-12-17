package prometheus

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) Series(x context.Context) (v1.TSDBResult, error) {
	return c.client.TSDB(x)
}
