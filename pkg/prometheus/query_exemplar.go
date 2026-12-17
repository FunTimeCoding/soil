package prometheus

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"time"
)

func (c *Client) QueryExemplar(
	x context.Context,
	q string,
	start time.Time,
	end time.Time,
) ([]v1.ExemplarQueryResult, error) {
	return c.client.QueryExemplars(x, q, start, end)
}
